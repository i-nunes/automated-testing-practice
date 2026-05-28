@Regression @Billing
Feature: Subscription cancellation

  @Smoke
  Scenario: Cancel an active subscription
    Given a user with an active subscription
    When they cancel the subscription
    Then the subscription status becomes cancelled

  Scenario: Access remains until period end after cancellation
    Given a user who cancelled their subscription
    When the billing period has not yet ended
    Then the user retains access until the period ends
