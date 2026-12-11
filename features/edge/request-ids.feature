@S01b
Feature: Request IDs and logs at the edge
  An Operator follows one request through the logs by its request ID.

  Rule: Every request has a request ID

    @US-24
    Scenario: A request without an ID gets one
      Given the edge is running
      When Visitor calls the edge without a request ID
      Then the response carries a request ID

    @US-24
    Scenario: A request keeps the ID the client sent
      Given the edge is running
      When Visitor calls the edge with the request ID "frieda-abc"
      Then the response carries the request ID "frieda-abc"

    @US-24
    Scenario: Two requests get different IDs
      Given the edge is running
      When Visitor makes two requests without a request ID
      Then the two responses carry different request IDs

    @US-24
    Scenario: A refused request still carries a request ID
      Given Visitor holds no access token
      When Visitor calls a protected endpoint
      Then Visitor is told to sign in
      And the response carries a request ID

  Rule: Each request leaves one structured log line

    @US-24
    Scenario: A request leaves one log line with its ID
      Given the edge is running
      When Visitor calls the edge with the request ID "frieda-abc"
      Then Operator finds one log line for the request ID "frieda-abc"

    @US-24
    Scenario: The log line is JSON
      Given the edge is running
      When Visitor calls the edge with the request ID "frieda-abc"
      Then the log line for the request ID "frieda-abc" is valid JSON

  Rule: Secrets are never logged

    @US-24
    Scenario: An access token is not logged
      Given the edge is running
      When Visitor calls the edge with the access token "token-secret-1"
      Then no log line contains "token-secret-1"

    @US-24
    Scenario: An API key is not logged
      Given the edge is running
      When Visitor calls the edge with the API key "key-secret-1"
      Then no log line contains "key-secret-1"

    @US-24 @wip
    Scenario: A password is not logged
      Given the edge is running
      When Visitor signs up as "frieda@example.com" with the password "password-secret-1"
      Then no log line contains "password-secret-1"

  Rule: The request ID travels from the edge to identity

    @US-24
    Scenario: Identity logs the request ID the edge received
      Given the edge and identity are running
      When Visitor makes a call that reaches identity with the request ID "frieda-abc"
      Then identity logs the request ID "frieda-abc"
