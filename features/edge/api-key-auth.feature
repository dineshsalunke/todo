@S05
Feature: API key authentication
  An Integration calls protected endpoints with an API key and acts as the key's owner.

  Rule: A valid API key is accepted

    @US-03
    Scenario: Integration calls a protected endpoint with a valid key
      Given a User has an API key
      When Integration calls a protected endpoint with the key
      Then Integration gets the answer

    @US-03
    Scenario: The endpoint acts for the key's owner
      Given a User has an API key
      When Integration calls a protected endpoint with the key
      Then the endpoint acts for that User

    @US-03
    Scenario: The Integration sees exactly what the owner sees
      Given a User has a todo titled "Pay rent" and an API key
      When Integration lists todos with the key
      Then Integration sees the todo "Pay rent"

    @US-03
    Scenario: Using a key updates its last-used date
      Given a User has an API key
      When Integration calls a protected endpoint with the key
      Then the key shows today as its last-used date

  Rule: A revoked or invalid API key is refused at once

    @US-03
    Scenario: A revoked key is refused straight away
      Given a User has an API key that an Integration has just used
      And the User has revoked the key
      When Integration calls a protected endpoint with the key
      Then Integration is told to sign in

    @US-03
    Scenario Outline: Integration cannot use a bad key
      Given Integration holds a key that is <problem>
      When Integration calls a protected endpoint with the key
      Then Integration is told to sign in

      Examples:
        | problem   |
        | unknown   |
        | malformed |
