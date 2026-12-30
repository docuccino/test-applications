# Security

## Report a weakness

Use "Report a vulnerability" on the Security tab of this repository. It is private. Do not open an issue for it.
Say which application and route, and send the request. You can expect an answer within a week.

These applications hold no real data and are not served anywhere. A weakness still matters, because people copy code
from them.

## What is weak on purpose

An API document has to describe weak APIs too. Each of these has a comment in the code that starts with `Deliberate:`.
Anything else is a mistake, so please report it. `make check` fails when such a comment is not listed here.

### go/laravel

| Where | What is weak | What a real application does |
|---|---|---|
| `go/laravel/database/seeders/seeders.go` | The accounts of the demo all have a password that everybody can read. | Never seeds accounts where others can reach them. |
| `go/laravel/handlers/registrations/registrations.go` | Signing up tells whether an address has an account. | Answers the same for every address, and says the rest in a mail. |
| `go/laravel/handlers/framework/screens/screens.go` | A screen may send its key in the query, where logs keep it. | Takes keys in a header only. |
| `go/laravel/actions/actions.go` | Anybody who sees the message in Slack can press its button. | Looks up who pressed it, and asks a policy. |
| `go/laravel/routes/portal.go` | Everybody shares one limit on holding a slot, so one caller can use it up. | Limits each customer too. |
| `go/laravel/handlers/courses/courses.go` | Any site may show the flyer of a course in a frame. | Names the sites that it trusts. |
| `go/laravel/handlers/creditstatements/month.go` | A month that is not one is a 500. | Answers with a 404 or a 422. |
| `go/laravel/handlers/rates/rates.go` | A currency without rates makes the handler panic, which is a 500. | Checks that there are rates. |

## What is protected, and where to look

For `go/laravel`:

- Who may do what: `accounts/` for roles and scopes, `policies/` for single things.
- Separate partners: `integrations/partner.go`. A partner's query always has the partner in it.
- Webhooks that we send: `delivery/public.go` refuses private networks, also when a name leads to one later.
- Webhooks that we get: `signature/` and `integrations/signed.go` refuse a wrong or old signature.
- Uploads: each form says which types and sizes it takes, and files get names of our own.
