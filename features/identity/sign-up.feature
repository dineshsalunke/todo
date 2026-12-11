@S02
Feature: Sign up
  A Visitor signs up with an email and a password to keep their own todos.

  Rule: Signing up creates an account

    @US-01
    Scenario: Visitor signs up with a new email
      Given no User exists with the email "frieda@example.com"
      When Visitor signs up as "frieda@example.com" with a valid password
      Then Visitor gets an account

    @US-01
    Scenario: Visitor does not see the password in the response
      Given no User exists with the email "frieda@example.com"
      When Visitor signs up as "frieda@example.com" with a valid password
      Then Visitor does not see the password in the response

    @US-01
    Scenario: Visitor does not see the password hash in the response
      Given no User exists with the email "frieda@example.com"
      When Visitor signs up as "frieda@example.com" with a valid password
      Then Visitor does not see the password hash in the response

    @US-01
    Scenario: The new User starts with a 15 minute reminder lead time
      Given no User exists with the email "frieda@example.com"
      When Visitor signs up as "frieda@example.com" with a valid password
      Then the new User has a reminder lead time of 15 minutes

  Rule: A password is stored only as a hash

    @US-01
    Scenario: The stored password is a hash
      Given no User exists with the email "frieda@example.com"
      When Visitor signs up as "frieda@example.com" with the password "correct horse"
      Then the stored password is a hash and not "correct horse"

  Rule: An email belongs to one account, whatever its letter case

    @US-01
    Scenario Outline: Visitor cannot reuse an email in any letter case
      Given a User exists with the email "frieda@example.com"
      When Visitor signs up as "<email>" with a valid password
      Then Visitor is told the email is already taken

      Examples:
        | email              |
        | frieda@example.com |
        | Frieda@Example.com |
        | FRIEDA@EXAMPLE.COM |

    @US-01
    Scenario: A refused sign-up leaves the first account unchanged
      Given a User exists with the email "frieda@example.com" and the password "correct horse"
      When Visitor signs up as "Frieda@Example.com" with the password "battery staple"
      Then the User keeps the password "correct horse"

  Rule: A password is at least 8 characters

    @US-01
    Scenario: Visitor signs up with a password of exactly 8 characters
      Given no User exists with the email "frieda@example.com"
      When Visitor signs up as "frieda@example.com" with the password "12345678"
      Then Visitor gets an account

    @US-01
    Scenario Outline: Visitor cannot sign up with a short password
      Given no User exists with the email "frieda@example.com"
      When Visitor signs up as "frieda@example.com" with the password "<password>"
      Then Visitor is told the password is invalid

      Examples:
        | password |
        | short    |
        | 1234567  |

  Rule: An email must look like an email

    @US-01
    Scenario Outline: Visitor cannot sign up with a malformed email
      When Visitor signs up as "<email>" with a valid password
      Then Visitor is told the email is invalid
      And no account is created

      Examples:
        | email        |
        | frieda       |
        | frieda@      |
        | @example.com |
