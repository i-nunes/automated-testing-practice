@Regression @Billing
Feature: Subscription reactivation

  @Smoke
  Scenario: Reactivate a cancelled subscription
    Given a user with a cancelled subscription still in grace period
    When they choose to reactivate
    Then the subscription becomes active again

  Scenario: Cannot reactivate after grace period
    Given a user whose subscription grace period has expired
    When they attempt to reactivate
    Then they are prompted to start a new subscription
