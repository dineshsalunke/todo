@S01
Feature: Local platform
  An Operator brings up the local cluster so every service finds the shared parts it needs.
  Probe workloads stand in for the edge and identity until S01b replaces them with the real services.

  Background:
    Given the local cluster is running

  Rule: Traffic enters through one ingress

    Scenario: Operator reaches a workload through the ingress
      Given a probe workload is deployed behind the ingress
      When Operator calls the ingress
      Then Operator gets the answer from the probe workload

    Scenario: Operator reaches the ingress over a trusted certificate
      Given cert-manager has issued the ingress certificate
      When Operator calls the ingress securely
      Then Operator gets the answer from the probe workload
      And the certificate was issued by cert-manager

  Rule: Every service has its own database and role

    Scenario: The database cluster is healthy
      Given the shared database cluster has been created
      When Operator checks the database cluster
      Then Operator sees the cluster is ready
      And Operator sees one database for each service

    Scenario Outline: A service uses its own database
      Given the "<service>" role exists
      When Operator connects as the "<service>" role to the "<service>" database
      Then Operator can read and write in the database

      Examples:
        | service      |
        | identity     |
        | todo         |
        | notification |
        | media        |

    Scenario Outline: A service cannot use another service's database
      Given the "<service>" role exists
      When Operator connects as the "<service>" role to the "<other>" database
      Then Operator is told the access is not allowed

      Examples:
        | service      | other        |
        | identity     | todo         |
        | todo         | notification |
        | notification | media        |
        | media        | identity     |

  Rule: Valkey and SeaweedFS are reachable inside the cluster

    Scenario: Valkey keeps a value
      Given Valkey is running
      When Operator stores a value in Valkey
      Then Operator gets the same value back

    Scenario: SeaweedFS keeps an object
      Given the media bucket exists
      When Operator stores an object in the media bucket
      Then Operator gets the same object back

    Scenario: Backups have their own bucket
      Given the media bucket exists
      When Operator lists the buckets
      Then Operator sees a separate backup bucket
      And the backup bucket has its own credentials

  Rule: Database backups can be restored

    Scenario: Operator takes a backup
      Given the "todo" database holds a marker row
      When Operator takes a backup of the database cluster
      Then the backup completes
      And the backup is stored in the backup bucket

    Scenario: Database changes are archived
      Given backups are switched on
      When a service changes its database
      Then the changes reach the backup bucket

    Scenario: Operator restores a backup into a new cluster
      Given a completed backup holds a marker row in the "todo" database
      When Operator restores the backup into a new database cluster
      Then the new cluster becomes ready
      And Operator finds the marker row in the "todo" database

  Rule: Network policies keep services apart

    Scenario: A pod outside the services cannot reach the databases
      Given a pod that is not a service is running
      When the pod connects to the database cluster
      Then the connection is refused

    Scenario: The ingress cannot reach a domain service directly
      Given a probe pod stands in for the "identity" service
      When the ingress calls the probe pod
      Then the call is refused

    Scenario: The edge can reach a domain service
      Given a probe pod stands in for the "identity" service
      When the edge calls the probe pod
      Then the edge gets an answer
