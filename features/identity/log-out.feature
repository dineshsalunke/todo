@S04
Feature: Log out
  A User logs out to end their login session.

  Rule: Logging out revokes the refresh token

    @US-02a
    Scenario: User logs out
      Given a User is signed in
      When User logs out with the refresh token
      Then User is logged out

    @US-02a
    Scenario: A refresh token no longer works after log out
      Given a User is signed in
      And the User has logged out
      When User refreshes with the refresh token
      Then User is told to sign in

    @US-02a
    Scenario: Logging out leaves the User's other login sessions alone
      Given a User is signed in on two devices
      And the first device has logged out
      When the second device refreshes with its refresh token
      Then the second device gets a new access token and a new refresh token

  Rule: Log out needs a valid refresh token

    @US-02a
    Scenario Outline: Visitor cannot log out with a bad refresh token
      Given Visitor holds a refresh token that is <problem>
      When Visitor logs out with the refresh token
      Then Visitor is told to sign in

      Examples:
        | problem  |
        | unknown  |
        | tampered |
