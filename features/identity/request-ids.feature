@S01b
Feature: Request IDs and logs in identity
  An Operator follows one request into identity by its request ID.

  Rule: Identity keeps the request ID it was sent

    @US-24
    Scenario: A call keeps the request ID the caller sent
      Given identity is running
      When the edge calls identity with the request ID "frieda-abc"
      Then Operator finds one identity log line for the request ID "frieda-abc"

    @US-24
    Scenario: A call without a request ID gets one
      Given identity is running
      When a caller calls identity without a request ID
      Then Operator finds one identity log line with a request ID

  Rule: Identity logs are JSON and hold no secrets

    @US-24
    Scenario: The identity log line is JSON
      Given identity is running
      When the edge calls identity with the request ID "frieda-abc"
      Then the identity log line for the request ID "frieda-abc" is valid JSON

    @US-24
    Scenario: A secret sent to identity is not logged
      Given identity is running
      When the edge calls identity with the secret "secret-value-1"
      Then no identity log line contains "secret-value-1"
