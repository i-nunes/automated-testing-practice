@Regression @Billing
Feature: Coupon and discount codes

  @Smoke
  Scenario: Valid coupon reduces invoice total
    Given a user at the checkout step
    When they apply a valid discount coupon
    Then the invoice total is reduced by the coupon amount

  Scenario: Expired coupon is rejected
    Given a user at the checkout step
    When they apply an expired coupon code
    Then an error message states the coupon is no longer valid

  Scenario: Coupon cannot be applied twice
    Given a user who already used a single-use coupon
    When they attempt to apply the same coupon again
    Then the system rejects the duplicate use
