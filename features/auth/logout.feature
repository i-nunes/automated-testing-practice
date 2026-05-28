@regression @Auth
Feature: Logout

  @smoke
  Scenario: Successful logout
    Given a logged-in user
    When they click the logout button
    Then they are redirected to the login page

  Scenario: Session is invalidated after logout
    Given a logged-in user
    When they log out
    Then their session token is no longer valid
