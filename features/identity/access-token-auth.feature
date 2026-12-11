@S03
Feature: Access token authentication
  A protected endpoint accepts a valid access token and refuses anything else.

  Rule: A valid access token is accepted

    @US-02
    Scenario: User calls a protected endpoint with a valid access token
      Given a User is signed in
      When User calls a protected endpoint with the access token
      Then User gets the answer

    @US-02
    Scenario: The endpoint acts for the User who owns the token
      Given a User is signed in
      When User calls a protected endpoint with the access token
      Then the endpoint acts for that User

  Rule: An expired, tampered or missing access token returns the same refusal

    @US-02
    Scenario Outline: Visitor cannot use a bad access token
      Given Visitor holds an access token that is <problem>
      When Visitor calls a protected endpoint with the access token
      Then Visitor is told to sign in

      Examples:
        | problem               |
        | expired               |
        | tampered              |
        | signed by another key |

    @US-02
    Scenario: Visitor cannot call a protected endpoint without a token
      Given Visitor holds no access token
      When Visitor calls a protected endpoint
      Then Visitor is told to sign in

  Rule: Sign up and log in need no token

    @US-02
    Scenario Outline: Visitor reaches a public endpoint without a token
      Given Visitor holds no access token
      When Visitor calls the "<endpoint>" endpoint
      Then Visitor is not told to sign in

      Examples:
        | endpoint |
        | sign up  |
        | log in   |
