@S03
Feature: Log in
  A User logs in with an email and a password to get tokens for their requests.

  Rule: Correct details give an access token and a refresh token

    @US-02
    Scenario: User logs in with correct details
      Given a User exists with the email "frieda@example.com" and the password "correct horse"
      When User logs in as "frieda@example.com" with the password "correct horse"
      Then User gets an access token and a refresh token

    @US-02
    Scenario: User sees when the access token expires
      Given a User exists with the email "frieda@example.com" and the password "correct horse"
      When User logs in as "frieda@example.com" with the password "correct horse"
      Then User sees when the access token expires

    @US-02
    Scenario: The access token is short-lived and the refresh token long-lived
      Given a User exists with the email "frieda@example.com" and the password "correct horse"
      When User logs in as "frieda@example.com" with the password "correct horse"
      Then the access token expires before the refresh token

    @US-02
    Scenario: User logs in with the email in another letter case
      Given a User exists with the email "frieda@example.com" and the password "correct horse"
      When User logs in as "Frieda@Example.com" with the password "correct horse"
      Then User gets an access token and a refresh token

    @US-02
    Scenario: User does not see the password in the response
      Given a User exists with the email "frieda@example.com" and the password "correct horse"
      When User logs in as "frieda@example.com" with the password "correct horse"
      Then User does not see the password in the response

  Rule: A wrong email and a wrong password are refused the same way

    @US-02
    Scenario Outline: Visitor cannot log in with wrong details
      Given a User exists with the email "frieda@example.com" and the password "correct horse"
      When Visitor logs in as "<email>" with the password "<password>"
      Then Visitor is told the email or password is wrong

      Examples:
        | email              | password      |
        | nobody@example.com | correct horse |
        | frieda@example.com | wrong horse   |

    @US-02
    Scenario: An unknown email and a wrong password give the same message
      Given a User exists with the email "frieda@example.com" and the password "correct horse"
      When Visitor tries an unknown email and then a wrong password
      Then both refusals carry the same message
