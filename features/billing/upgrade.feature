@Regression @Billing
Feature: Plan upgrade

  @Smoke
  Scenario: Upgrade from basic to pro
    Given a user on the basic plan
    When they upgrade to the pro plan
    Then the new plan is immediately active

  Scenario: Prorated charge is applied on upgrade
    Given a user on the basic plan mid-cycle
    When they upgrade to the pro plan
    Then a prorated charge appears on the next invoice
