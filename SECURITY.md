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
| `go/laravel/routes/portal.go` | Everybody who is signed in shares one limit on holding a slot, so one customer can use it up for the others. | Limits each customer too. |
| `go/laravel/handlers/rates/rates.go` | A currency without rates makes the handler panic, which is a 500. | Checks that there are rates. |

### php/laravel

| Where | What is weak | What a real application does |
|---|---|---|
| `php/laravel/database/seeders/DatabaseSeeder.php` | The accounts of the demo all have a password that everybody can read. | Never seeds accounts where others can reach them. |
| `php/laravel/app/Providers/AppServiceProvider.php` | Everybody who is signed in shares one limit on holding a slot, so one customer can use it up for the others. | Limits each customer too. |
| `php/laravel/app/Auth/PretendGoogle.php` | On your own machine, everybody can sign in as one invented customer. | Has a test account at the provider. |
| `php/laravel/app/Auth/ScreenKey.php` | An old screen may send its key in the query, where logs keep it. | Takes keys in a header only. |
| `php/laravel/app/Http/Controllers/RateController.php` | A currency without rates is an error that nobody caught, which is a 500. | Checks that there are rates. |
| `php/laravel/app/Http/Requests/RegistrationRequest.php` | Signing up tells whether an address has an account. | Answers the same for every address, and says the rest in the mail. |

## What is protected, and where to look

Each line is a class of weakness that was looked for in every route of `go/laravel`. The attacks that once worked are
tests in `tests/feature/security_test.go`. `php/laravel` is not finished. Its attacks are in `tests/Feature`, for the
routes that it has.

- **A narrow token stays narrow.** Every route names the scope it needs, in `routes/`. Those that need none are listed
  with the reason in `tests/feature/scopes_test.go`, and a new route in neither fails that test. An answer has no
  customer, ticket, invoice, team or loan in it that the token may not read by itself: `accounts/scopes.go`.
- **What is hidden stays hidden.** Nothing that hangs on a deleted ticket or customer, or on a course that is not
  announced, can be read, changed, counted or sold. Every lookup begins in `models/`, and `tests/feature/hidden_test.go`
  finds one that does not.
- **A token is not the account.** A new email address needs the password. A new password ends every token.
- **Two changes at once.** Of two requests that change one account, such as the password twice, or the address while the
  password changes, one wins and the other gets a 409: `accounts/users.go`, and `tests/feature/at_once_test.go`.
  A device is lent, a slot is held and a place is sold to one of those who ask at once. Of two things that want one
  name, the second gets the 422 of the form.
  Administrators cannot take the right from themselves, or suspend themselves, so one of them is always left.
- **Who may do what.** `accounts/` has the roles, and `policies/` the single things. A button in Slack asks them too.
- **A suspended account can only leave.** Its sessions and tokens are refused wherever one is needed, and are a guest's
  where none is: `accounts/active.go` and `accounts/optional.go`. `tests/feature/scopes_test.go` looks at every route.
- **When others fail.** A payment without an answer may have taken money, so only the same key can go on with it. A mail
  server that is down does not show who has an account. These are in `tests/feature/outside_test.go`.
- **Guessing.** Every route that says whether a password is right has a limit. A network has one for all addresses
  together: `accounts/guesses.go`.
- **Doing it twice.** An invoice is claimed before the card is charged, and the same `Idempotency-Key` gets the first
  answer: `billing/payment.go`. The gateway gets keys that belong to one invoice. A mail that comes twice is one ticket.
  An approval works once, for whoever got it: `handlers/framework/repairs`. So does a recovery code.
- **What the public sees.** The author of an article is an id and a name. No answer has a path or an address of ours in
  it, or says how many accounts there are.
- **Sizes.** Pages, lists, uploads and the answers of webhooks have a maximum. An import has the limits of a form.
- **Requests that we send.** `delivery/` refuses private networks, also when a name leads to one later. It follows no
  redirects, and has a limit on time and size.
- **Requests that we get.** `signature/` and `integrations/signed.go` refuse a wrong or old signature.
- **Separate partners.** A partner's query always has the partner in it: `integrations/partner.go`.
- **Uploads.** Each form says which types and sizes it takes, and files get names of our own. They are deleted with what
  they hang on, or what somebody deleted would stay on the disk, and an upload that fails leaves none: `files/`. A
  cover is for whoever may read its article.
