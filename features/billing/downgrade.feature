@Billing
Feature: Plan downgrade

  Scenario: Downgrade from pro to basic
    Given a user on the pro plan
    When they request a downgrade to basic
    Then the downgrade takes effect at the end of the billing cycle

  Scenario: Downgrade retains access until cycle end
    Given a user who requested a downgrade
    When the billing cycle has not yet ended
    Then the user still has pro-level access
