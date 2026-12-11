@S05
Feature: Manage API keys
  A User creates, lists and revokes API keys so that third-party tools can act for them.

  Rule: The full key is shown once, and only a hash is stored

    @US-03
    Scenario: User creates an API key
      Given a User is signed in
      When User creates an API key named "CI bot"
      Then User sees the full key

    @US-03
    Scenario: User cannot see the full key again
      Given a User is signed in
      And the User has created an API key named "CI bot"
      When User lists their API keys
      Then User does not see the full key

    @US-03
    Scenario: The stored key is a hash
      Given a User is signed in
      And the User has created an API key named "CI bot"
      When Operator reads the stored API key
      Then the stored value is a hash and not the full key

    @US-03
    Scenario: User cannot create a key without a name
      Given a User is signed in
      When User creates an API key without a name
      Then User is told the name is invalid

    @US-03
    Scenario: Visitor cannot create a key
      Given Visitor holds no access token
      When Visitor creates an API key named "CI bot"
      Then Visitor is told to sign in

  Rule: The list shows what identifies a key, never the key

    @US-03
    Scenario: The list shows the name, a short prefix and the created date
      Given a User is signed in
      And the User has created an API key named "CI bot"
      When User lists their API keys
      Then User sees the key "CI bot" with a short prefix and its created date

    @US-03
    Scenario: A key never used shows no last-used date
      Given a User is signed in
      And the User has created an API key named "CI bot"
      When User lists their API keys
      Then User sees the key "CI bot" was never used

    @US-03
    Scenario: A used key shows its last-used date
      Given a User is signed in
      And an Integration has used the API key named "CI bot"
      When User lists their API keys
      Then User sees the key "CI bot" with today as its last-used date

    @US-03
    Scenario: User does not see another User's keys
      Given a User is signed in
      And another User has an API key named "Secret bot"
      When User lists their API keys
      Then User does not see the key "Secret bot"

  Rule: A User can revoke their own keys

    @US-03
    Scenario: User revokes an API key
      Given a User is signed in
      And the User has created an API key named "CI bot"
      When User revokes the key "CI bot"
      Then the key "CI bot" is revoked

    @US-03
    Scenario: User cannot revoke another User's key
      Given a User is signed in
      And another User has an API key named "Secret bot"
      When User revokes the key "Secret bot"
      Then User is told the key was not found

    @US-03
    Scenario: User cannot revoke a key that does not exist
      Given a User is signed in
      When User revokes a key that does not exist
      Then User is told the key was not found
