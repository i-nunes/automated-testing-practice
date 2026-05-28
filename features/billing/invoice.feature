@Regression @Billing
Feature: Invoice generation

  @Smoke
  Scenario: Invoice is generated after payment
    Given a completed payment
    When the billing cycle closes
    Then an invoice is available for download

  Scenario: Invoice shows correct line items
    Given a completed payment with multiple items
    When the user opens the invoice
    Then all line items and totals are accurate
