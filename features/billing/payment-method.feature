@regression @Billing
Feature: Payment method management

  @smoke
  Scenario: Add a new credit card
    Given a logged-in user
    When they add a valid credit card
    Then the card is saved as a payment method

  Scenario: Remove an existing payment method
    Given a user with a saved payment method
    When they delete that payment method
    Then it no longer appears in their account
