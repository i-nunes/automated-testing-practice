/* Core logic
1. Walks the features/ tree
2. Find "leaf" folders - folders that have files but no subfolders
3. Group those leaf folders by their immediate parent under feature/ (e.g. checkout, auth)
4. If a group has more than N files, split into multiple jobs
5. Print a YAML file where each job has a list of its .feature files
*/
package main

import (
    "fmt"
    "io/fs"
    "log"
    "os"
    "path/filepath"
    "strings"
	"strconv"
	"bytes"
	"encoding/json"
	"text/template"
)

type Job struct {
	Name string // e.g. "billing"
	Folder string // e.g. "features/billing"
	Features []string // list of .feature file paths
	PartNumber int // 0 means no split, 1,2,3... means it was split
}

// hasNoSubfolders returns true if the given folder has no subdirectories.
func hasNoSubfolders(folder string) (bool, error) {
	hasSubFolders := false
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// WalkDir visits the root folder itself first, skip it
		if d.IsDir() && path != folder {
			hasSubFolders = true
			return filepath.SkipDir // stop walking this branch early
		}
		return nil
	})
	
	return !hasSubFolders, err
}


// listLeafs finds all directories that contain files but no subdirectories
func listLeafs(folder string) ([]string, error) {
	var leafs []string
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		isLeaf, err := hasNoSubfolders(path)
		if err != nil {
			return nil // skip on error instead of aborting
		}
		if d.IsDir() && isLeaf {
			leafs = append(leafs, path)
		}
		return nil
	})
	return leafs, err
}

// fileContainsTag reads a .feature file and checks if it contains the given tag string.
func fileContainsTag(path string, tag string) (bool, error) {
    if filepath.Ext(path) != ".feature" {
        return false, nil
    }
    content, err := os.ReadFile(path)
    if err != nil {
        return false, err
    }
    return strings.Contains(string(content), tag), nil
}

// FolderDoesNotContainTag returns true when no file in the folder has the tag.
// If tag is empty, always returns false (meaning: include everything).
func FolderDoesNotContainTag(folder string, tag string) (bool, error) {
    if len(tag) == 0 {
        return false, nil // empty tag = include all
    }
    containsTag := false
    err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
        if err != nil || containsTag {
            return nil
        }
        found, err := fileContainsTag(path, tag)
        if found {
            containsTag = true
        }
        return err
    })
    return !containsTag, err
}

// listFiles returns all .feature files in a folder that contain the given tag.
// If tag is empty, all .feature files are returned without reading their contents.
func listFiles(folder string, tag string) []string {
    var list []string
    files, err := os.ReadDir(folder)
    if err != nil {
        log.Fatalf("Error reading directory '%s': %v", folder, err)
    }
    for _, file := range files {
        if filepath.Ext(file.Name()) != ".feature" {
            continue
        }
        path := filepath.Join(folder, file.Name())
        if tag == "" {
            list = append(list, path)
            continue
        }
        hasTag, _ := fileContainsTag(path, tag)
        if hasTag {
            list = append(list, path)
        }
    }
    return list
}

// listJobs groups leaf folders into jobs, keyed by their immediate child name under featureDir.
func listJobs(featureDir string, tag string) map[string]Job {
    jobs := make(map[string]Job)
    leafFolders, _ := listLeafs(featureDir)

    for _, folder := range leafFolders {
        // Get the top-level bucket name, e.g. "billing" from "features/billing/subdir"
        rel, _ := filepath.Rel(featureDir, folder)
        parts := strings.Split(rel, string(filepath.Separator))
        bucket := parts[0]

        doesNotContainTag, _ := FolderDoesNotContainTag(folder, tag)
        if doesNotContainTag {
            continue
        }

        job, exists := jobs[bucket]

        if exists {
            job.Features = append(job.Features, listFiles(folder, tag)...)
            jobs[bucket] = job
            continue
        }
        jobs[bucket] = Job{
            Name:     bucket,
            Folder:   filepath.Join(featureDir, bucket),
            Features: listFiles(folder, tag),
        }
    }
    return jobs
}

// breakJob splits a job with many features into multiple smaller jobs.
// Example: 25 files with batchSize=10 -> 3 chunks of [9, 8, 8]
//          NOT [10, 10, 5] - it distributes evenly.
func breakJob(job Job, batchSize int) map[string]Job {
    jobs := make(map[string]Job)
    n := len(job.Features)
    if batchSize <= 0 || n == 0 {
        return jobs
    }

    chunks := (n + batchSize - 1) / batchSize  // ceil(n / batchSize)
    idealSize := (n + chunks - 1) / chunks      // ceil(n / chunks)

    start := 0
    for i := 0; i < chunks; i++ {
        end := start + idealSize
        if end > n {
            end = n
        }
        id := job.Name + "-" + strconv.Itoa(i+1)
        jobs[id] = Job{
            Name:       job.Name,
            Folder:     job.Folder,
            Features:   job.Features[start:end],
            PartNumber: i + 1,
        }
        start = end
    }
    return jobs
}

func buildOneJob(buf *bytes.Buffer, job Job) {
	const jobTemplate = `{{.Name}}{{- if .PartNumber}}-{{.PartNumber}}{{end}}:
  stage: test
  variables:
    FILELIST: "{{join .Features ","}}"
  script:
    - echo "Running {{len .Features}} features"
    - ./executor
`
	t := template.Must(template.New("").Funcs(template.FuncMap{
		"join": strings.Join,
		"len":  func(s []string) int { return len(s) },
	}).Parse(jobTemplate))

	t.Execute(buf, job)
}

func generateYAML(jobs map[string]Job, batchSize int) string {
	var buf bytes.Buffer
	for _, job := range jobs {
		if len(job.Features) <= batchSize {
			buildOneJob(&buf, job)
			continue
		}
		for _, part := range breakJob(job, batchSize) {
			buildOneJob(&buf, part)
		}
	}
	return buf.String()
}

// generateJSON outputs a GitHub Actions matrix JSON:
// {"include":[{"filelist":"a.feature,b.feature"},{"filelist":"c.feature"}]}
func generateJSON(jobs map[string]Job, batchSize int) string {
	type Entry struct {
		Filelist string `json:"filelist"`
	}
	var entries []Entry
	for _, job := range jobs {
		if len(job.Features) <= batchSize {
			entries = append(entries, Entry{Filelist: strings.Join(job.Features, ",")})
			continue
		}
		for _, part := range breakJob(job, batchSize) {
			entries = append(entries, Entry{Filelist: strings.Join(part.Features, ",")})
		}
	}
	out, _ := json.Marshal(map[string]any{"include": entries})
	return string(out)
}

func main() {
	featureDir := os.Getenv("FEATURE_DIR_CI")
	if featureDir == "" {
		featureDir = "./features"
	}

	tag := os.Getenv("GREP_TAG")

	batchSize := 5
	if s := os.Getenv("JOBS_BATCH_SIZE"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			batchSize = n
		}
	}

	jobs := listJobs(featureDir, tag)
	if os.Getenv("OUTPUT_FORMAT") == "json" {
		fmt.Print(generateJSON(jobs, batchSize))
	} else {
		fmt.Print(generateYAML(jobs, batchSize))
	}
}
