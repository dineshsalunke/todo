@S01b
Feature: Identity health checks
  An Operator checks whether identity is alive and ready so the platform knows when to restart it or send it traffic.

  Rule: Liveness says the process is up

    @US-23
    Scenario: Operator sees identity is alive
      Given identity is running
      When Operator checks if identity is alive
      Then Operator sees identity is alive

    @US-23
    Scenario Outline: Liveness does not depend on its dependencies
      Given identity is running
      And <dependency> is down
      When Operator checks if identity is alive
      Then Operator sees identity is alive

      Examples:
        | dependency |
        | Postgres   |
        | Valkey     |

  Rule: Readiness needs every dependency to answer

    @US-23
    Scenario: Operator sees identity is ready
      Given identity is running
      And Postgres and Valkey answer
      When Operator checks if identity is ready
      Then Operator sees identity is ready

    @US-23
    Scenario Outline: Identity is not ready when a dependency is down
      Given identity is running
      And <dependency> is down
      When Operator checks if identity is ready
      Then Operator sees identity is not ready
      And Operator sees the failing check "<check>"

      Examples:
        | dependency | check    |
        | Postgres   | postgres |
        | Valkey     | valkey   |

  Rule: Health checks need no sign-in

    @US-23
    Scenario Outline: Visitor reaches a health check without a token
      Given Visitor holds no access token
      When Visitor checks if identity is <check>
      Then Visitor is not told to sign in

      Examples:
        | check |
        | alive |
        | ready |
