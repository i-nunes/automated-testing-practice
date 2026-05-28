@Billing
Feature: Free trial

  Scenario: User starts a free trial
    Given an authenticated user with no prior trial
    When they start the free trial for a plan
    Then the trial is active for the configured period

  Scenario: Trial expires and user is notified
    Given a user with an expiring trial
    When the trial end date passes
    Then the user receives an expiry notification
