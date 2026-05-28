@regression @Billing
Feature: Subscription management

  @smoke
  Scenario: User subscribes to a plan
    Given an authenticated user with no active subscription
    When they select a plan and confirm payment
    Then their subscription is active

  Scenario: Subscription appears on account page
    Given an active subscription
    When the user visits their account page
    Then the subscription details are displayed
