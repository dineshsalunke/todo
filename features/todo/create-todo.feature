@S06
Feature: Create a todo
  A User creates a todo to track something they need to do.

  Rule: A title is required

    @US-05
    Scenario: User creates a todo with only a title
      Given a User is signed in
      When User creates a todo titled "Pay rent"
      Then User gets the todo "Pay rent"

    @US-05
    Scenario: User cannot create a todo without a title
      Given a User is signed in
      When User creates a todo without a title
      Then User is told the title is invalid

    @US-05
    Scenario: User cannot create a todo with a blank title
      Given a User is signed in
      When User creates a todo titled "   "
      Then User is told the title is invalid

    @US-05
    Scenario: A new todo is not done
      Given a User is signed in
      When User creates a todo titled "Pay rent"
      Then the todo "Pay rent" is not done

  Rule: Description, due date, priority, project and tags are optional

    @US-05 @wip
    Scenario: User creates a todo with every optional detail
      Given a User is signed in
      And the User has a project "Home" and a tag "bills"
      When User creates a todo titled "Pay rent" with every optional detail
      Then User gets the todo "Pay rent" with every detail they gave

    @US-05
    Scenario: A todo without a due date has none
      Given a User is signed in
      When User creates a todo titled "Pay rent"
      Then the todo "Pay rent" has no due date

    @US-05
    Scenario: A due date that is not a date is refused
      Given a User is signed in
      When User creates a todo titled "Pay rent" due "next friday-ish"
      Then User is told the due date is invalid

  Rule: Priority is low, medium or high, and medium by default

    @US-05
    Scenario: A todo without a priority is medium
      Given a User is signed in
      When User creates a todo titled "Pay rent"
      Then the todo "Pay rent" has the priority medium

    @US-05
    Scenario Outline: User creates a todo with each priority
      Given a User is signed in
      When User creates a todo titled "Pay rent" with the priority "<priority>"
      Then the todo "Pay rent" has the priority <priority>

      Examples:
        | priority |
        | low      |
        | medium   |
        | high     |

    @US-05
    Scenario: A priority outside the three is refused
      Given a User is signed in
      When User creates a todo titled "Pay rent" with the priority "urgent"
      Then User is told the priority is invalid

  Rule: The project and tags must belong to the User

    @US-05 @wip
    Scenario: User creates a todo in their own project
      Given a User is signed in
      And the User has a project "Home"
      When User creates a todo titled "Pay rent" in the project "Home"
      Then the todo "Pay rent" is in the project "Home"

    @US-05 @wip
    Scenario: User cannot use another User's project
      Given a User is signed in
      And another User has a project "Secret"
      When User creates a todo titled "Pay rent" in the project "Secret"
      Then User is told the project is invalid

    @US-05 @wip
    Scenario: User cannot use a project that does not exist
      Given a User is signed in
      When User creates a todo titled "Pay rent" in a project that does not exist
      Then User is told the project is invalid

    @US-05 @wip
    Scenario: User creates a todo with their own tags
      Given a User is signed in
      And the User has the tags "bills" and "home"
      When User creates a todo titled "Pay rent" with the tags "bills" and "home"
      Then the todo "Pay rent" has the tags "bills" and "home"

    @US-05 @wip
    Scenario: User cannot use another User's tag
      Given a User is signed in
      And another User has a tag "secret"
      When User creates a todo titled "Pay rent" with the tag "secret"
      Then User is told the tag is invalid

  Rule: A todo with a due date gets a reminder

    @US-05 @wip
    Scenario: A due date schedules a reminder
      Given a User is signed in
      When User creates a todo titled "Pay rent" due tomorrow
      Then a reminder is scheduled for the todo "Pay rent"

    @US-05 @wip
    Scenario: A todo without a due date schedules no reminder
      Given a User is signed in
      When User creates a todo titled "Pay rent"
      Then no reminder is scheduled for the todo "Pay rent"

  Rule: Only a signed-in User can create a todo

    @US-05
    Scenario: Visitor cannot create a todo
      Given Visitor holds no access token
      When Visitor creates a todo titled "Pay rent"
      Then Visitor is told to sign in
