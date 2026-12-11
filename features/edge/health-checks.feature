@S01b
Feature: Edge health checks
  An Operator checks whether the edge is alive and ready so the platform knows when to restart it or send it traffic.

  Rule: Liveness says the process is up

    @US-23
    Scenario: Operator sees the edge is alive
      Given the edge is running
      When Operator checks if the edge is alive
      Then Operator sees the edge is alive

    @US-23
    Scenario: Liveness does not depend on Valkey
      Given the edge is running
      And Valkey is down
      When Operator checks if the edge is alive
      Then Operator sees the edge is alive

  Rule: Readiness needs every dependency to answer

    @US-23
    Scenario: Operator sees the edge is ready
      Given the edge is running
      And Valkey answers
      When Operator checks if the edge is ready
      Then Operator sees the edge is ready

    @US-23
    Scenario: The edge is not ready when Valkey is down
      Given the edge is running
      And Valkey is down
      When Operator checks if the edge is ready
      Then Operator sees the edge is not ready
      And Operator sees the failing check "valkey"

  Rule: Health checks need no sign-in

    @US-23
    Scenario Outline: Visitor reaches a health check without a token
      Given Visitor holds no access token
      When Visitor checks if the edge is <check>
      Then Visitor is not told to sign in

      Examples:
        | check |
        | alive |
        | ready |
