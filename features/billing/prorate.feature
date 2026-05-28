@Billing
Feature: Proration calculation

  Scenario: Proration is calculated on mid-cycle upgrade
    Given a user who upgrades mid-billing-cycle
    When the invoice is generated
    Then the charge reflects only the remaining days at the new rate

  Scenario: No proration on same-tier plan switch
    Given a user switching between plans of equal price
    When the switch is processed
    Then no proration adjustment appears on the invoice
