@S06
Feature: View a todo
  A User views one of their todos to see its details.

  Rule: A User sees all the details of their own todo

    @US-06
    Scenario: User views their own todo
      Given a User has a todo titled "Pay rent"
      When User views the todo "Pay rent"
      Then User sees the todo "Pay rent"

    @US-06 @wip
    Scenario: User sees every field including the project and tags
      Given a User has a todo "Pay rent" with every optional detail
      When User views the todo "Pay rent"
      Then User sees every detail, including the project and the tags

  Rule: Another User's, a deleted or a missing todo is not found

    @US-06
    Scenario: User cannot view another User's todo
      Given another User has a todo titled "Secret plan"
      And a User is signed in
      When User views the todo "Secret plan"
      Then User is told the todo was not found

    @US-06
    Scenario: User cannot view a deleted todo
      Given a User has a deleted todo titled "Old chore"
      When User views the todo "Old chore"
      Then User is told the todo was not found

    @US-06
    Scenario: User cannot view a todo that does not exist
      Given a User is signed in
      When User views a todo that does not exist
      Then User is told the todo was not found

    @US-06
    Scenario: Another User's todo and a missing todo get the same answer
      Given another User has a todo titled "Secret plan"
      And a User is signed in
      When User views the todo "Secret plan" and then a todo that does not exist
      Then both answers carry the same message

  Rule: Only a signed-in User can view a todo

    @US-06
    Scenario: Visitor cannot view a todo
      Given Visitor holds no access token
      When Visitor views a todo
      Then Visitor is told to sign in
