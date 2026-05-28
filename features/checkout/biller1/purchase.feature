@Regression @Checkout
Feature: Purchase flow

  @Smoke
  Scenario: Successful credit card purchase
    Given a user with valid credentials
    When they submit a purchase with a valid card
    Then the order is confirmed

  Scenario: Purchase with expired card fails
    Given a user with valid credentials
    When they submit a purchase with an expired card
    Then an error message is shown