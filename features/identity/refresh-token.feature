@S04
Feature: Refresh token
  A User swaps a refresh token for new tokens to stay signed in safely.

  Rule: Refreshing gives a new access token and a new refresh token

    @US-02a
    Scenario: User refreshes with a valid refresh token
      Given a User is signed in
      When User refreshes with the refresh token
      Then User gets a new access token and a new refresh token

    @US-02a
    Scenario: The new access token is accepted
      Given a User is signed in
      When User refreshes with the refresh token
      Then the new access token is accepted by a protected endpoint

    @US-02a
    Scenario: The new refresh token can be used again
      Given a User is signed in
      And the User has refreshed once
      When User refreshes with the newest refresh token
      Then User gets a new access token and a new refresh token

  Rule: A refresh token works only once

    @US-02a
    Scenario: The old refresh token stops working after a refresh
      Given a User is signed in
      And the User has refreshed once
      When User refreshes with the old refresh token
      Then User is told to sign in

  Rule: Reusing an old refresh token ends that login session

    @US-02a
    Scenario: Reuse of an old refresh token revokes the newest one
      Given a User is signed in
      And the User has refreshed once
      When someone refreshes with the old refresh token
      Then the newest refresh token is refused

    @US-02a
    Scenario: Reuse leaves the User's other login sessions alone
      Given a User is signed in on two devices
      And the first device has refreshed once
      When someone refreshes with the first device's old refresh token
      Then the second device can still refresh

  Rule: An invalid refresh token is refused

    @US-02a
    Scenario Outline: Visitor cannot refresh with a bad refresh token
      Given Visitor holds a refresh token that is <problem>
      When Visitor refreshes with the refresh token
      Then Visitor is told to sign in

      Examples:
        | problem  |
        | unknown  |
        | tampered |
        | expired  |

    @US-02a
    Scenario: An access token cannot be used to refresh
      Given a User is signed in
      When User refreshes with the access token
      Then User is told to sign in

    @US-02a
    Scenario: A refresh token cannot be used as an access token
      Given a User is signed in
      When User calls a protected endpoint with the refresh token
      Then User is told to sign in

  Rule: A refresh token is stored only as a hash

    @US-02a
    Scenario: The stored refresh token is a hash
      Given a User is signed in
      When Operator reads the stored login session
      Then the stored value is a hash and not the refresh token
