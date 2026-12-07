Feature: Authentication
  Admin users need session-based access so protected app areas remain private.

  @SCN-AUTH-001 @api @e2e @critical
  Scenario: Anonymous visitor sees the login experience
    Given an administrator exists and no session cookie is present
    When the visitor opens the app
    Then the current session is unauthenticated
    And the login form is shown

  @SCN-AUTH-002 @api @e2e @critical
  Scenario: Admin signs in with valid credentials
    Given an administrator exists and initial setup is complete
    When the admin signs in with valid credentials
    Then the current session is authenticated
    And protected navigation is available

  @SCN-AUTH-003 @api
  Scenario: Invalid credentials are rejected
    Given an administrator exists
    When a visitor signs in with an invalid password
    Then the login request is rejected
    And no authenticated session is created
