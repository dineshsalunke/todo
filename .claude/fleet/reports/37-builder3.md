# Report 37 — builder3
Status: done

## What changed
- features/identity/log-in.feature (new): @S03, 2 Rules, 7 scenarios (1 outline), @US-02. Tokens on correct details, expiry shown, access token expires before refresh token, wrong email and wrong password refused with one message.
- features/identity/access-token-auth.feature (new): @S03, 3 Rules, 6 scenarios (2 outlines), @US-02. Valid token accepted and acts for its owner; expired, tampered, other-key and missing token all return "told to sign in"; sign up and log in need no token.

## How it was verified
Scratch Go checker (gherkin/go v35.1.0, not committed): `ok` on both files; no trailing spaces. `conv cards` on a .feature path still returns only the general card, so the gherkin card was read directly.

## Deviations from the brief and why
- Issue body was a placeholder; scope from US-02 and the global rule "every endpoint accepts a JWT or API key, except sign-up, login, health".
- Second file lives in features/identity/ because of the claim; the middleware itself runs in the edge, so S01b/S06 may want it moved to features/edge/. Slug left neutral.
- Assumptions beyond the story text: login email is case-insensitive (follows sign-up); response hides the password; "short-lived" and "long-lived" tested as access token expires before refresh token; a token signed by another key is refused; a missing token is refused; sign up and log in are open (from the global rule). "Protected endpoint" is a stand-in, to be replaced by a real route (S06) in step code.
- API-key auth is not covered here (S05). Health checks are not covered (US-23).

## Conventions
Gherkin card GHK-1..19. New phrases for the shared list: "<Role> is told to sign in" (already listed), "Visitor is told the email or password is wrong", "User gets an access token and a refresh token", "Visitor holds an access token that is <problem>".

## Follow-ups / risks
- Step code needs a way to mint expired, tampered and foreign-key tokens (test clock or test signing key).
- "Wrong message is the same" needs a response comparison step.
- "Visitor is not told to sign in" for sign up / log in is weak by meaning; the e2e can assert the call is processed instead.
- Moved access-token-auth.feature to features/edge/ (coordinator review): the middleware runs in the edge.
