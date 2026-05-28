@Regression @Checkout
Feature: Refund flow

  @Smoke
  Scenario: Full refund on same day
    Given an existing completed order
    When a refund is requested within 24h
    Then the full amount is returned