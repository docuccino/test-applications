# What Laravel for PHP shows

Made from [features.json](../../features.json) by `make features`. Do not change it here.

245 routes, counted by method, and 1546 recorded answers. Of the routes, 190 are shared: every application of this
repository has them and answers them the same. The other 55 show what Laravel for PHP does its own way.

"Shared" says whether every application should have the feature. "In the API" says whether it can change what a
client sends or gets.

## Routes

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **methods**: One address answers several methods, each in its own way. | yes | yes | `GET /api/tickets/{ticket}`<br>`PATCH /api/tickets/{ticket}`<br>`DELETE /api/tickets/{ticket}` |
| **resources**: A set of routes reads, makes, changes and removes one kind of thing. | yes | yes | `GET /api/customers`<br>`POST /api/customers`<br>`GET /api/customers/{customer}`<br>`PUT /api/customers/{customer}`<br>`DELETE /api/customers/{customer}` |
| **nested-resources**: Things of a thing have addresses below it. | yes | yes | `GET /api/tickets/{ticket}/comments`<br>`GET /api/tickets/{ticket}/comments/{comment}`<br>`DELETE /api/teams/{team}/members/{user}` |
| **single-resources**: A thing that everybody has one of needs no id. | yes | yes | `GET /api/v2/preferences`<br>`PUT /api/v2/preferences`<br>`DELETE /api/v2/preferences`<br>`GET /api/tickets/{ticket}/rating` |
| **put-and-patch**: PUT and PATCH reach the same handler. | yes | yes | `PUT /api/articles/{article}`<br>`PATCH /api/articles/{article}` |
| **parameter-kinds**: A parameter takes only a number, a UUID, a ULID, or what a pattern allows. Anything else is a 404. | yes | yes | `GET /api/credits/{credit}`<br>`GET /api/invoices/{invoice}`<br>`GET /api/v2/storerooms/{storeroom}` |
| **enum-parameters**: A parameter takes one of a few words. | yes | yes | `GET /api/status/{component}` |
| **optional-parameters**: A parameter at the end may be left out. | yes | yes | `GET /api/v2/calendar/{year}/{month}` |
| **rest-of-path**: A parameter takes the rest of the path, slashes too. | no | yes | `GET /api/framework/guides/{path}` |
| **other-key**: A thing is found by its slug or number, not by its id. | yes | yes | `GET /api/teams/{team}`<br>`GET /api/v2/courses/{course}`<br>`GET /api/v1/devices/{serial}` |
| **several-names**: One address stands for things of different kinds. | yes | yes | `GET /api/references/{reference}` |
| **api-versions**: Two versions of the API stand side by side, and the old one names the new one and the day it ends. | yes | yes | `GET /api/v1/devices`<br>`GET /api/v2/devices` |
| **version-header**: A client pins the revision it was made for with a header, and every answer names the revision. | yes | yes | `GET /api/v2/devices` |
| **own-domain**: Some routes exist only on a domain, whose first part is a parameter. | yes | yes | `GET /api/partners/hello` |
| **redirects**: An address moved, for now or for good. | yes | yes | `ANY /api/v1/routers`<br>`ANY /api/v1/courses/{year}`<br>`ANY /pricing` |
| **fallback**: What matches no route has an answer of its own, also for a POST. | yes | yes | `GET /api/v2/{fallback}`<br>`POST /api/v2/{fallback}`<br>`GET /{fallback}` |
| **options**: A route answers OPTIONS and says what may be sent. | yes | yes | `OPTIONS /api/v2/devices` |
| **method-not-allowed**: An address does not take every method. The 405 says which it takes. | yes | yes | `PATCH /api/credits/{credit}`<br>`DELETE /api/v2/hours` |
| **automatic-options**: The framework answers OPTIONS for an address that has no route for it. | no | yes | `OPTIONS /plans` |
| **cors**: A browser on another site may ask first, and gets the CORS headers. | yes | yes | `GET /api/v2/devices`<br>`OPTIONS /api/v2/devices` |
| **any-method**: A route answers every method. | no | yes | `ANY /api/framework/screens/mirror` |
| **method-list**: A route answers a list of methods. | no | yes | `PUT /api/framework/screens/{screen}/heartbeat`<br>`POST /api/framework/screens/{screen}/heartbeat` |
| **method-override**: A POST says in a header that it is another method. | no | yes | `POST /api/v2/preferences` |
| **timeouts**: The framework cuts a route off that takes too long, with a 503. | no | yes | Not shown. Laravel for PHP cuts no request off. PHP and the server in front of it have limits, and then their own answer. |
| **time-limited-work**: Work inside a request that takes too long is a 504. | yes | yes | `GET /api/v2/attendance/forecast` |
| **foreign-handlers**: A handler of the standard library stands among those of the framework. | no | yes | Not shown. PHP has no handlers in its standard library that a route could lead to. |
| **health**: The framework has an address that says whether it runs. | no | yes | `GET /up` |
| **scoped-keys**: A thing is found by another key, and only among those of the thing before it in the address. | no | yes | `GET /api/framework/makers/{maker}/devices/{device}` |
| **route-says-missing**: A route says itself that a thing is missing, with another status. | no | yes | `GET /api/framework/visits/{visit}`<br>`DELETE /api/framework/visits/{visit}` |
| **creatable-singleton**: Laravel makes all the routes of a thing that there is one of, or none. | no | yes | `GET /api/framework/devices/{device}/network`<br>`POST /api/framework/devices/{device}/network`<br>`PUT /api/framework/devices/{device}/network`<br>`PATCH /api/framework/devices/{device}/network`<br>`DELETE /api/framework/devices/{device}/network` |
| **query-method**: A search has a body, with the method QUERY. | no | yes | `QUERY /api/framework/work-orders` |
| **shallow-resources**: The key of the parent is only in the paths that need it. | no | yes | `GET /api/framework/devices/{device}/work-orders`<br>`POST /api/framework/devices/{device}/work-orders`<br>`GET /api/framework/work-orders/{order}`<br>`PUT /api/framework/work-orders/{order}`<br>`PATCH /api/framework/work-orders/{order}`<br>`DELETE /api/framework/work-orders/{order}` |
| **binding-by-hand**: The application says itself how a value in the path is looked up. | no | yes | `GET /api/framework/work-orders/track/{tracked}` |

## Requests

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **query-parameters**: The query holds text, numbers, dates, booleans and lists. | yes | yes | `GET /api/v2/devices`<br>`GET /api/admin/reports/volume`<br>`GET /api/search` |
| **sort-direction**: A direction to sort by that is neither up nor down is a 400. | yes | yes | `GET /api/v2/devices` |
| **malformed-query**: A query that cannot be read is a 400. | yes | yes | `GET /api/v2/courses` |
| **json-bodies**: A JSON body has nested objects, lists, dates, and fields that may be null or absent. | yes | yes | `POST /api/tickets`<br>`POST /api/teams`<br>`POST /api/invoices` |
| **json-list-body**: The body is a list, not an object. | yes | yes | `POST /api/tickets/import` |
| **form-bodies**: The same route takes JSON and a form. | yes | yes | `POST /api/v2/feedback` |
| **read-by-hand**: A handler reads a body without rules, so a wrong one is a 400. | no | yes | `PUT /api/framework/screens/{screen}/heartbeat` |
| **raw-bodies**: A handler takes any bytes. | no | yes | `POST /api/framework/screens/checksum`<br>`ANY /api/framework/screens/mirror` |
| **uploads**: A file comes with a form, checked for its kind and size. | yes | yes | `POST /api/profile/avatar`<br>`POST /api/articles/{article}/cover`<br>`POST /api/tickets/{ticket}/attachments`<br>`POST /api/v2/devices/{device}/photo` |
| **body-limits**: A body, a file or a form with too much in it is a 413. | yes | yes | `POST /api/v2/devices/{device}/inspections`<br>`POST /api/v2/devices/{device}/photo` |
| **request-headers**: A header changes what happens. | yes | yes | `POST /api/invoices/{invoice}/payments`<br>`GET /api/v2/devices` |
| **trimming**: Spaces around a text go, and a text with nothing in it is null. | yes | yes | `POST /api/customers`<br>`POST /contact` |
| **transforms**: A field is written in small letters or in capitals before the rules look at it. | yes | yes | `POST /api/customers`<br>`POST /api/invoices`<br>`POST /api/tags` |
| **idempotency**: A payment has a key of its own. Sent twice, it charges once and gets the first answer. | yes | yes | `POST /api/invoices/{invoice}/payments` |
| **unknown-outcome**: When the payment provider does not answer, nobody knows whether the card was charged. The same key asks again, and any other is refused. | yes | yes | `POST /api/invoices/{invoice}/payments`<br>`POST /api/inbound/payments` |
| **repeated-messages**: Another application may send a message twice, and gets the first answer. | yes | yes | `POST /api/inbound/emails`<br>`POST /api/inbound/payments` |
| **cookies**: Answers set, change and forget cookies. | yes | yes | `GET /api/v2/preferences`<br>`PATCH /api/v2/preferences`<br>`DELETE /api/v2/preferences` |
| **content-negotiation**: The client chooses between types, and one that cannot be had is a 406. | yes | yes | `GET /api/v2/devices/export`<br>`GET /api/v2/live/slots` |
| **localisation**: The language of the client changes messages and texts. | yes | yes | `GET /api/v2/languages`<br>`POST /api/v2/feedback`<br>`POST /api/v2/bookings` |
| **injected-fields**: Fields that come from the path and from who is asking, whatever the body says. | no | yes | `POST /api/framework/customers/{customer}/visits` |
| **one-of-two-bodies**: A field of the body says which other fields there are. | no | yes | `POST /api/framework/customers/{customer}/visits` |

## Validation

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **validation-errors**: What is wrong with each field comes back in a 422. | yes | yes | `POST /api/tickets`<br>`POST /api/v2/devices` |
| **browser-forms**: A browser that sends a form with mistakes goes back to the page, which shows them and what was typed. | yes | yes | `POST /contact`<br>`GET /contact`<br>`POST /login` |
| **query-validation**: A broken rule in the query is a 422, the same as one in the body. | yes | yes | `GET /api/search`<br>`GET /api/customers/{customer}/statement`<br>`GET /api/admin/reports/volume` |
| **lenient-queries**: A wrong value that the query could do without is left out, and the answer is good. | yes | yes | `GET /api/invoices`<br>`GET /api/search`<br>`GET /api/v2/devices` |
| **query-rules-by-default**: Without a word from the application, the framework answers a broken rule in the query with a 400. | no | yes | Not shown. Laravel for PHP answers every broken rule with a 422, also one in the query: see query-validation. |
| **conditional-rules**: A field is needed, or not allowed, because of another. | yes | yes | `POST /api/tickets/{ticket}/transitions`<br>`POST /api/v2/bookings`<br>`POST /api/v2/registrations` |
| **nested-rules**: Each item of a list, and each field of an object in it, has rules. | yes | yes | `POST /api/invoices`<br>`POST /api/tickets/import`<br>`POST /api/v2/devices/{device}/inspections` |
| **format-rules**: Rules for addresses, networks, colours, dates, codes and files. | yes | yes | `PUT /api/v2/storerooms/{storeroom}/sensor`<br>`POST /api/v2/loans`<br>`POST /api/tags`<br>`POST /api/v2/devices` |
| **own-rules**: A rule that the application wrote. | yes | yes | `POST /api/v2/registrations`<br>`POST /api/webhooks` |
| **unique-and-exists**: A value has to be new, or has to exist. | yes | yes | `POST /api/categories`<br>`POST /api/v2/registrations`<br>`POST /api/invoices` |
| **open-objects**: An object takes keys that are not known before. | yes | yes | `PATCH /api/v2/storerooms/{storeroom}/settings`<br>`POST /api/webhooks` |
| **checked-ahead**: A form asks whether its fields are right, and nothing is stored. | no | yes | `POST /api/framework/registrations` |
| **rules-together**: What was sent is looked at once more as a whole, after each field is right. | no | yes | `PUT /api/framework/courses/{course}/devices` |
| **unknown-fields**: A field that nobody knows is an error, and only the first error is said. | no | yes | `POST /api/framework/devices/{device}/network`<br>`PATCH /api/framework/devices/{device}/network` |
| **any-of**: One field may be one of several shapes. | no | yes | `POST /api/framework/devices/{device}/network` |
| **rules-from-a-schema**: The rules come from a JSON Schema. | no | yes | `PUT /api/framework/work-orders/{order}/self-test` |
| **rules-by-route**: Two routes read the same data object, and each has rules of its own. | no | yes | `PUT /api/framework/visits/{visit}/done`<br>`PUT /api/framework/visits/{visit}/missed` |

## Answers

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **json-answers**: Objects, lists, nested models, and keys that may be absent. | yes | yes | `GET /api/tickets/{ticket}`<br>`GET /api/v2/devices/{device}` |
| **envelopes**: Some answers stand in a wrapper, others do not. | yes | yes | `GET /api/customers/{customer}`<br>`GET /api/partners/devices/{device}` |
| **created**: What was made comes back with a 201. | yes | yes | `POST /api/articles`<br>`POST /api/v2/devices` |
| **accepted**: The work is done later, so the answer is a 202. | yes | yes | `POST /api/tickets/import`<br>`POST /api/inbound/emails` |
| **multi-status**: One request changes several things, and the 207 has the status of each. | yes | yes | `POST /api/tickets/resolutions` |
| **no-content**: There is nothing to say, so the answer is a 204. | yes | yes | `DELETE /api/tickets/{ticket}`<br>`DELETE /api/credits/{credit}`<br>`GET /api/admin/reports/satisfaction` |
| **see-other**: The answer is at another address, with a 303. | yes | yes | `POST /api/v2/loans` |
| **two-shapes**: One route has more than one good answer. | yes | yes | `POST /api/v2/tokens`<br>`GET /api/references/{reference}`<br>`PUT /api/teams/{team}/service-level` |
| **text**: An answer is plain text, or JSON that is one value and no object. | yes | yes | `GET /api/ping`<br>`POST /api/v2/slots/{slot}/hold` |
| **html**: An answer is a page. | yes | yes | `GET /api/v2/courses/{course}/flyer`<br>`GET /plans`<br>`GET /help/{article}`<br>`GET /contact` |
| **csv-streams**: A long list is sent as CSV, row by row. | yes | yes | `GET /api/tickets/export`<br>`GET /api/v2/devices/export` |
| **json-streams**: A long list is sent as JSON, one item at a time. | yes | yes | `GET /api/tickets/export`<br>`GET /api/v2/devices/export` |
| **downloads**: A file has a name and a type, and is saved. | yes | yes | `GET /api/attachments/{attachment}`<br>`GET /api/invoices/{invoice}/download`<br>`GET /api/v2/devices/{device}/photo/original` |
| **inline-files**: A file is shown, not saved. | yes | yes | `GET /api/articles/{article}/cover`<br>`GET /api/v2/devices/{device}/photo`<br>`GET /api/v2/floors/{floor}` |
| **ranges**: A client asks for a part of a file. | yes | yes | `GET /api/v2/devices/{device}/photo` |
| **conditional-requests**: A client that has the newest copy gets a 304, and one that has an old copy cannot change it. | yes | yes | `GET /api/v2/courses/{course}`<br>`PATCH /api/v2/devices/{device}` |
| **cache-headers**: The answer says how long it may be kept, and by whom. | yes | yes | `GET /api/v2/hours`<br>`GET /api/v2/attendance` |
| **entity-tags**: The framework makes the ETag and compares it. | no | yes | `GET /api/framework/makers/{maker}/deployed` |
| **server-sent-events**: Events arrive while the connection stays open, and it can go on where it stopped. | yes | yes | `GET /api/tickets/progress`<br>`GET /api/v2/live/slots`<br>`GET /api/v2/live/announcements`<br>`GET /api/v2/live/storerooms/{storeroom}/climate` |
| **response-headers**: Middleware adds a header to every answer. | yes | yes | `GET /api/status` |
| **dates-and-numbers**: Days, moments, decimals as text, UUIDs, ULIDs and network addresses each have one form. | yes | yes | `GET /api/v2/storerooms/{storeroom}`<br>`GET /api/invoices/{invoice}`<br>`GET /api/v2/devices/{device}` |
| **passed-on**: The answer of another service is passed on, or its failure. | yes | yes | `GET /api/v2/carrier` |
| **api-resources**: A class of its own says what an answer has of a model, and leaves out what was not asked for, one field or several together. | no | yes | `GET /api/framework/makers`<br>`GET /api/framework/makers/{maker}`<br>`PATCH /api/framework/makers/{maker}` |
| **json-api**: An answer follows JSON:API, with types, relationships and what is included. | no | yes | `GET /api/framework/inventory/devices`<br>`GET /api/framework/inventory/devices/{device}` |
| **markdown**: An answer is Markdown. | no | yes | `GET /api/framework/articles/{article}/text` |
| **named-answers**: The application adds a kind of answer to those of Laravel. | no | yes | `GET /api/framework/work-orders/track/{tracked}` |

## Lists

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **page-numbers**: A list has pages with totals and links. | yes | yes | `GET /api/tickets`<br>`GET /api/customers`<br>`GET /api/admin/users` |
| **simple-pages**: A list has pages, but no total. | yes | yes | `GET /api/articles`<br>`GET /api/tickets/{ticket}/comments` |
| **cursors**: A list goes on from a mark, not from a page. | yes | yes | `GET /api/categories/{category}/articles`<br>`GET /api/v2/devices`<br>`POST /api/v2/devices/lookup` |
| **page-parameter**: The page has another name in the query. | yes | yes | `GET /api/v1/devices` |
| **pages-by-hand**: A list that is not in the database has pages too. | yes | yes | `GET /api/v2/languages`<br>`GET /api/v2/languages/feed` |
| **filters**: A list is filtered by known fields, and an unknown one is a 400. | yes | yes | `GET /api/tickets`<br>`GET /api/customers` |
| **sorts**: A list is sorted by known fields, both ways. | yes | yes | `GET /api/tickets`<br>`GET /api/articles` |
| **includes**: A client asks for related things, counts and sums. | yes | yes | `GET /api/tickets`<br>`GET /api/customers`<br>`GET /api/v2/courses` |
| **sparse-fields**: A client asks for only some fields. | yes | yes | `GET /api/tags` |
| **query-builder**: The package of the framework has more filters, includes and names of its own. | no | yes | `GET /api/framework/makers`<br>`GET /api/framework/makers/{maker}` |
| **text-search**: A search in the database, with pages. | yes | yes | `GET /api/search` |
| **search-engine**: The search of the framework, over an index. | no | yes | `GET /api/framework/search/makers` |
| **page-meta**: The numbers of a page are under `meta` and its addresses under `links`, and the application adds something of its own. | no | yes | `GET /api/framework/makers`<br>`GET /api/framework/inventory/devices` |
| **data-objects**: A data object of laravel-data is wrapped, and has a value that is worked out. | no | yes | `GET /api/framework/visits`<br>`GET /api/framework/visits/{visit}` |
| **lazy-fields**: A client asks for more fields of a data object with include. | no | yes | `GET /api/framework/visits`<br>`GET /api/framework/visits/{visit}` |
| **kept-keys**: A collection keeps its keys, so it is an object and no list. | no | yes | `GET /api/framework/makers/lookup` |

## Models

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **relations**: A thing comes with one or many others, and with their number. | yes | yes | `GET /api/tickets/{ticket}`<br>`GET /api/teams/{team}`<br>`GET /api/v2/topics/{topic}` |
| **aggregates**: A thing comes with the least, the most, the sum or the average of others. | yes | yes | `GET /api/customers`<br>`GET /api/v2/courses/{course}` |
| **through-relations**: A thing comes with things that belong to its things. | no | yes | `GET /api/framework/makers/{maker}` |
| **pivot-values**: What joins two things has values of its own. | yes | yes | `GET /api/teams/{team}/members`<br>`GET /api/v2/courses/{course}` |
| **sync-results**: Setting a whole relation says what was added, changed and removed. | no | yes | `PUT /api/framework/courses/{course}/devices`<br>`POST /api/framework/courses/{course}/topics/toggle` |
| **soft-deletes**: What was removed can come back. Until then, everything that hangs on it is a 404 too. | yes | yes | `DELETE /api/tickets/{ticket}`<br>`POST /api/tickets/{ticket}/restore`<br>`GET /api/tickets/{ticket}/comments`<br>`GET /api/attachments/{attachment}` |
| **enums**: A field holds one of a few values. | yes | yes | `GET /api/tickets`<br>`GET /api/invoices` |
| **hidden-fields**: A model has fields that no answer shows. | yes | yes | `GET /api/profile`<br>`GET /api/webhooks` |
| **own-types**: A field has a type with a form of its own, such as a colour. | yes | yes | `GET /api/tags`<br>`GET /api/v2/devices/{device}` |
| **locks**: Something that another request is busy with is a 423. | yes | yes | `POST /api/v2/courses/{course}/renumber` |
| **models-as-answers**: A model is the answer itself, with fields that it works out and fields that it hides. | no | yes | `GET /api/framework/parts`<br>`GET /api/framework/parts/{part}`<br>`POST /api/framework/parts`<br>`POST /api/framework/parts/{part}/deliveries` |

## Who is asking

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **bearer-tokens**: A client signs in for a token, lists its tokens and takes one back. | yes | yes | `POST /api/tokens`<br>`GET /api/tokens`<br>`DELETE /api/tokens/{token}`<br>`GET /api/v2/tokens/current` |
| **token-scopes**: A token may do only some things. | yes | yes | `GET /api/tickets`<br>`POST /api/articles`<br>`POST /api/v2/loans` |
| **sessions**: A browser signs in for a cookie, and the API takes that cookie too. | yes | yes | `POST /auth/session`<br>`DELETE /auth/session`<br>`GET /api/v2/card` |
| **sign-in-pages**: A browser that has to sign in is sent to the page for it, and then back to where it was going. Another client gets a 401. | yes | yes | `GET /account`<br>`GET /login`<br>`POST /login` |
| **guest-pages**: A page is for guests only, and sends somebody who is signed in elsewhere. | yes | yes | `GET /login`<br>`POST /login` |
| **csrf**: A request with a session needs a token against forgery. | no | yes | `GET /csrf-cookie`<br>`POST /auth/session` |
| **password-again**: Some things need the password again, or it is a 423. | yes | yes | `POST /auth/confirm-password`<br>`GET /api/v2/card` |
| **second-factor**: An account has a second factor, which is turned on, asked for and turned off. | yes | yes | `POST /auth/two-factor`<br>`POST /auth/two-factor/confirm`<br>`DELETE /auth/two-factor`<br>`GET /auth/two-factor-challenge`<br>`POST /auth/two-factor-challenge`<br>`POST /api/v2/tokens` |
| **recovery-codes**: Lost recovery codes are replaced by new ones, and the old ones stop. | yes | yes | `PUT /auth/two-factor/recovery-codes` |
| **recovery-sign-in**: Somebody signs in with a recovery code instead of six digits. It works once. | yes | yes | `POST /auth/two-factor-challenge` |
| **password-reset**: A forgotten password is replaced through a link in a mail. | yes | yes | `POST /passwords/links`<br>`GET /passwords/reset/{token}`<br>`POST /passwords/reset` |
| **email-verification**: An address is confirmed through a link in a mail, and some routes need that. | yes | yes | `GET /auth/email/verify`<br>`POST /auth/email/verification-notification`<br>`GET /auth/email/verify/{id}/{hash}`<br>`GET /api/v2/community` |
| **api-keys**: Another system has a key in a header. | yes | yes | `POST /api/inbound/emails`<br>`GET /api/partners/hello` |
| **own-guards**: A client is known in a way that the application made, also from the query, and it may be optional. | no | yes | `GET /api/framework/screens/me`<br>`GET /api/framework/screens/greeting` |
| **social-sign-in**: Somebody signs in with an account elsewhere. | no | yes | `GET /auth/{provider}/redirect`<br>`GET /auth/{provider}/callback` |
| **roles-and-policies**: What someone may do depends on their role and on the thing, with a reason in the 403. | yes | yes | `PATCH /api/tickets/{ticket}`<br>`POST /api/invoices`<br>`POST /api/teams` |
| **hidden-by-policy**: What someone may not see is a 404, not a 403. | yes | yes | `GET /api/admin/users`<br>`GET /api/v2/community` |
| **ownership**: Someone reaches only what is theirs. | yes | yes | `POST /api/v2/bookings/{booking}/links`<br>`GET /api/webhooks`<br>`DELETE /api/tokens/{token}` |
| **customer-separation**: A partner reaches only its own things. | yes | yes | `GET /api/partners/devices/{device}`<br>`GET /api/partners/credits/{credit}` |
| **signed-links**: A link holds a signature and an end, and works without signing in. | yes | yes | `GET /api/v2/bookings/{booking}`<br>`GET /api/v2/bookings/{booking}/pass` |
| **signed-webhooks**: Another service signs what it sends, and an old or changed message is refused. | yes | yes | `POST /api/inbound/payments` |
| **outgoing-webhooks**: The application signs what it sends to addresses that customers chose, never to a private network. | yes | yes | `POST /api/webhooks/{webhook}/deliveries` |
| **rate-limits**: Too many requests are a 429 that says when to come back, for each caller or for everybody. | yes | yes | `POST /api/v2/bookings`<br>`POST /api/v2/slots/{slot}/hold`<br>`POST /api/tokens` |
| **several-limits**: A route has a limit for a minute and a slower one: so many in a row, and then one every few hours. | yes | yes | `POST /auth/email/verification-notification` |
| **feature-flags**: A flag closes a route to some, or chooses the answer. | yes | yes | `POST /api/v2/loans`<br>`GET /api/v2/bookings/{booking}/pass` |
| **feature-flag-middleware**: The framework refuses with a 400 when a flag is off. | no | yes | `GET /api/framework/guides/{path}`<br>`GET /api/framework/transcripts/{language}` |
| **authorize-attributes**: The method that answers names the policy to ask, not the list of routes. | no | yes | `PATCH /api/framework/makers/{maker}` |
| **http-basic**: A password with every request, by HTTP Basic. | no | yes | `GET /api/framework/calendar.ics` |
| **controller-middleware**: The controller says itself who may use it. | no | yes | `GET /api/framework/work-orders/{order}`<br>`GET /api/framework/work-orders/export`<br>`GET /api/framework/work-orders/track/{tracked}` |
| **limits-by-answer**: Only some answers count for a limit. | no | yes | `GET /api/framework/work-orders/track/{tracked}` |

## Errors

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **default-errors**: The errors of the framework have a message, and nothing of the inside. | yes | yes | `GET /api/tickets/{ticket}`<br>`POST /api/tokens` |
| **problem-details**: Billing answers every error as application/problem+json. | yes | yes | `POST /api/credits/{credit}/charges`<br>`GET /api/credits/{credit}/statements/{month}` |
| **legacy-errors**: An old client gets each error of the route as a 200 with the status in the body. Without its key it still gets a 401. | yes | yes | `GET /api/legacy/credits/{credit}/balance` |
| **enveloped-errors**: Partners get an error in the same wrapper as an answer. | yes | yes | `GET /api/partners/credits/{credit}` |
| **errors-with-fields**: An error of the application has a status and fields of its own. | yes | yes | `POST /api/invoices/{invoice}/payments`<br>`POST /api/v2/bookings`<br>`GET /api/customers/{customer}/statement` |
| **many-statuses**: One route can fail in many ways, each with its status. | yes | yes | `POST /api/credits/{credit}/charges`<br>`POST /api/invoices/{invoice}/payments` |
| **retry-after**: An error says when to try again. | yes | yes | `GET /api/credits/{credit}/statements/{month}`<br>`POST /api/terminals/{credit}/charges` |
| **unexpected-errors**: A fault that nobody thought of is a 500. | yes | yes | `GET /api/rates/{currency}` |
| **maintenance**: The application is down for maintenance, and says when to try again. | no | yes | `GET /api/framework/screens/greeting` |

## Services of the framework

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **disk-routes**: The framework serves the files of its disks, some only with a signed link. | no | yes | `GET /uploads/{path}` |
| **signed-uploads**: A client sends a large file straight to a disk. | no | yes | `POST /api/framework/uploads`<br>`PUT /uploads/{path}` |
| **ai-answers**: A language model answers, whole or in a structure. | no | yes | Not shown. A model costs money and answers something else each time. A pretended one would show nothing of Laravel for PHP. |
| **ai-streams**: A language model answers while it thinks, in three formats. | no | yes | Not shown. As ai-answers. Streams of the application itself are in json-streams and server-sent-events. |
| **ai-approvals**: A language model waits until a person approves what it wants to do. An approval works once. | no | yes | Not shown. As ai-answers. |
| **broadcasting**: A client of the live messages asks whether it may join a channel. | no | yes | Not shown. It needs a server for sockets, or an account at a service, and the library of one of them. This application has neither. |
| **slack-actions**: A button in Slack calls the application, which looks up who pressed it. | no | yes | Not shown. Laravel for PHP sends messages to Slack, but has nothing for what a button there sends back. |
| **workflows**: Work of several days waits for a link to be opened, or for another system. | no | yes | Not shown. Laravel for PHP has queues, and no work that waits for days. |

## Not shown

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **debug-errors**: With debug on, an error also shows where it happened. | no | yes | Not shown. An API that others use has debug off, so the recording does too. |
| **inertia**: A page of a browser application comes as JSON with a special header. | no | yes | Not shown. It serves the pages of one frontend. It is no API for others, and this application has no frontend. |
| **sockets**: A connection carries messages both ways. | no | yes | Not shown. What goes over a socket is no answer to a request, so it cannot be recorded in evidence.json. |
| **trust-hosts**: A request for another host is refused. | no | yes | `GET /up` |
| **package-routes**: A package brings routes of its own. | no | yes | Not shown. Sanctum has one for its cookie, which is off: /csrf-cookie does the same. The other packages bring none. |

## No answer shows it

| Feature | Shared | In the API | Shown by |
|---|---|---|---|
| **configuration**: Settings come from the environment. | no | no | Not shown. Nothing of it reaches an answer. |
| **console**: Commands run in a terminal. | no | no | Not shown. Nothing of it reaches an answer. |
| **context**: Values travel with a request to logs and jobs. | no | no | Not shown. Nothing of it reaches an answer. |
| **deployment**: The application runs behind a proxy. | no | no | Not shown. Nothing of it reaches an answer. |
| **encryption**: Values are encrypted in the database. | no | no | Not shown. Nothing of it reaches an answer. |
| **events**: Listeners run beside a request. | no | no | Not shown. Nothing of it reaches an answer. |
| **factories-and-seeding**: Tests and the demo make their own data. | no | no | Not shown. Nothing of it reaches an answer. |
| **hashing**: Passwords are hashed. | no | no | Not shown. Nothing of it reaches an answer. |
| **page-head**: Pages have titles and tags. | no | no | Not shown. Nothing of it reaches an answer. |
| **lifecycle**: A request passes through the application. | no | no | Not shown. Nothing of it reaches an answer. |
| **logging**: What happens is logged. | no | no | Not shown. Nothing of it reaches an answer. |
| **lottery**: Something happens once in a while. | no | no | Not shown. Nothing of it reaches an answer. |
| **mail-and-notifications**: Messages are sent beside the request. | no | no | Not shown. Nothing of it reaches an answer. |
| **sms**: Text messages are sent beside the request. | no | no | Not shown. Nothing of it reaches an answer. |
| **migrations**: The database gets its tables. | no | no | Not shown. Nothing of it reaches an answer. |
| **processes**: Other programs are started. | no | no | Not shown. Nothing of it reaches an answer. |
| **queues**: Work waits for a worker. | no | no | Not shown. Nothing of it reaches an answer. |
| **redis**: Values live in Redis. | no | no | Not shown. Nothing of it reaches an answer. |
| **scheduling**: Work starts at a time of the day. | no | no | Not shown. Nothing of it reaches an answer. |
| **services**: Handlers get what they need from one place. | no | no | Not shown. Nothing of it reaches an answer. |
| **strings**: Text is changed in many ways. | no | no | Not shown. Nothing of it reaches an answer. |
| **structure-and-upgrades**: The folders of an application, and how to move to a new version. | no | no | Not shown. Nothing of it reaches an answer. |
| **testing**: Tests send requests without a server. | no | no | Not shown. Nothing of it reaches an answer. |
| **tracing**: Requests are followed through several services. | no | no | Not shown. Nothing of it reaches an answer. |
| **frontend-assets**: Scripts and styles are built. | no | no | Not shown. Nothing of it reaches an answer. |
| **image-changes**: A picture that somebody sends is made smaller, or gets another format. | no | no | Not shown. What comes back is a picture like any other. |

## Routes that only Laravel for PHP has

- `GET /api/framework/articles/{article}/text`
- `GET /api/framework/calendar.ics`
- `PUT /api/framework/courses/{course}/devices`
- `POST /api/framework/courses/{course}/topics/toggle`
- `POST /api/framework/customers/{customer}/visits`
- `DELETE /api/framework/devices/{device}/network`
- `GET /api/framework/devices/{device}/network`
- `PATCH /api/framework/devices/{device}/network`
- `POST /api/framework/devices/{device}/network`
- `PUT /api/framework/devices/{device}/network`
- `GET /api/framework/devices/{device}/work-orders`
- `POST /api/framework/devices/{device}/work-orders`
- `GET /api/framework/guides/{path}`
- `GET /api/framework/inventory/devices`
- `GET /api/framework/inventory/devices/{device}`
- `GET /api/framework/makers`
- `GET /api/framework/makers/lookup`
- `GET /api/framework/makers/{maker}`
- `PATCH /api/framework/makers/{maker}`
- `GET /api/framework/makers/{maker}/deployed`
- `GET /api/framework/makers/{maker}/devices/{device}`
- `GET /api/framework/parts`
- `POST /api/framework/parts`
- `GET /api/framework/parts/{part}`
- `POST /api/framework/parts/{part}/deliveries`
- `GET /api/framework/parts/{part}/drawing`
- `POST /api/framework/registrations`
- `POST /api/framework/screens/checksum`
- `GET /api/framework/screens/greeting`
- `GET /api/framework/screens/me`
- `ANY /api/framework/screens/mirror`
- `POST /api/framework/screens/{screen}/heartbeat`
- `PUT /api/framework/screens/{screen}/heartbeat`
- `GET /api/framework/search/makers`
- `GET /api/framework/transcripts/{language}`
- `POST /api/framework/uploads`
- `GET /api/framework/visits`
- `DELETE /api/framework/visits/{visit}`
- `GET /api/framework/visits/{visit}`
- `PUT /api/framework/visits/{visit}/done`
- `PUT /api/framework/visits/{visit}/missed`
- `QUERY /api/framework/work-orders`
- `GET /api/framework/work-orders/export`
- `GET /api/framework/work-orders/track/{tracked}`
- `DELETE /api/framework/work-orders/{order}`
- `GET /api/framework/work-orders/{order}`
- `PATCH /api/framework/work-orders/{order}`
- `PUT /api/framework/work-orders/{order}`
- `PUT /api/framework/work-orders/{order}/self-test`
- `GET /auth/{provider}/callback`
- `GET /auth/{provider}/redirect`
- `GET /csrf-cookie`
- `GET /up`
- `GET /uploads/{path}`
- `PUT /uploads/{path}`
