@Regression @Auth
Feature: Login

  @Smoke
  Scenario: Valid login
    Given a registered user
    When they log in with correct credentials
    Then they are redirected to the dashboard

  Scenario: Invalid password is rejected
    Given a registered user
    When they log in with an incorrect password
    Then an authentication error is shown

  Scenario: Account locked after too many attempts
    Given a registered user
    When they fail to log in 5 times in a row
    Then the account is temporarily locked
