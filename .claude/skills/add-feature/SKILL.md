---
name: add-feature
description: Add one feature, route or kind of answer to the helpdesk API in every application of this repository, recorded, attacked and named in features.json. Use when somebody asks to add, show or cover something, or to make something that `make missing` lists. Not for a whole new application (add-language) or for finding out what is missing (check-coverage).
---

# Add a feature

`CONTRIBUTING.md` has the steps for one application and a list of what is easy to forget. This is the order for all.

## 1. Look, and decide

```sh
make missing                                  # is it marked as missing?
grep -n '"sentence"' features.json            # or shown already, under another name?
jq -r '.applications | keys[]' features.json  # the applications that need it
```

Shared or the framework's? Ask whether a good developer of any other framework could answer the same, byte for byte
apart from ids and words. A helper of the framework does not make it the framework's: new recovery codes are one call in
Laravel, and still shared. It is the framework's when the framework itself decides the path, the headers or the format.

A shared feature needs a new `id` in `features.json` when a tool has something new to understand. When it is one more
route for the same thing, add the route to the feature that is there.

## 2. Write the contract

Before any code, without a word of a language or framework. It goes in the message of the commit, and in the pull
request:

```
PUT /auth/two-factor/recovery-codes   shared, feature recovery-codes, run "two factors"
For    somebody who is signed in with a session and gave the password in the last three hours
Takes  nothing
200    {"recovery_codes": [8 texts]}, Cache-Control: no-store. The old codes stop.
Cases  replaced 200 | guest 401 | suspended 403 | the password was too long ago 423 | no second factor 409
```

Every status that the route can give has a case. Take names of cases from the routes next to it. For the framework's own
feature the same block is enough, for its one application.

## 3. Write it in the reference

`go/laravel` for a shared feature, or else the application of that framework. Follow steps 2 to 4 of `CONTRIBUTING.md`:
code, requests in `tests/evidence`, `make record`.

- Read what the framework does when there is nothing to do. It may say nothing, and your route then answers 200.
- New requests go at the end of the part that they belong to. The clock and the data are then as the part left them, so
  make your own people and rows there.
- Name the scope of the route. One without, such as a route for a session, goes in `needNoScope` of
  `tests/feature/scopes_test.go`. Run `make -C go/laravel check` now: `make record` does not run that test.
- `ok` records the guest, the customer and the narrow token. `send` records everything else.
- `git diff --patience go/laravel/evidence.json | grep '^-'` after recording shows entries that changed, which needs a
  reason. Without `--patience` it shows many that did not.

## 4. Attack it

Ask the `security-reviewer` agent for the new route, before others copy it, and again for each of them. What worked
becomes a test in `tests/feature/security_test.go`, or its like, before you mend it.

## 5. Write it in the others

The recorded cases are now the contract. For each other application:

```sh
make missing APP=php/laravel RUN="two factors"   # fails, and says what is wrong, until nothing is
```

When its framework cannot do it, or a good developer would not, say so: `none` in the feature, or `differs` for one
answer. The reason names what the framework does. An application with `"unfinished": true` only needs the feature when
the run it belongs to is done there.

With several applications, give each to one agent, in its own worktree, after step 4 is committed. Give them the
contract, the run, the command above, and this: change only your own folder, and report a `none` or `differs` instead of
writing it. You alone write `features.json`, and you change the reference when two agents find the same thing wrong.

## 6. Name it, and check

1. `features.json`: the route in `shared_routes`, or in `framework_routes` of its application. The feature with an entry
   for every application, next to its kin, because `FEATURES.md` keeps the order and the group.
2. `coverage.json`: move it from `missing` to `features` in the row that had it.
3. `make features && make check`
4. The `application-reviewer` agent, for a shared feature or more than one route.

## Done

`make check` passes, `make record` changes nothing, the feature is no longer in `make missing`, and every application has
routes, `none` or `differs`. Commit the application with its recording, then `features.json` with the pages.
