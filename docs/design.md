# Design of evcore

## Goal

One command installs everything an operator needs to run charging stations.
Each component can be replaced.

`reference-csms` is a separate tool, for people who only want to use and test
the OCPP engine. This package is the full product.

## Rules

- This repository imports no engine package in its own code. A program here
  talks to the engines through their public APIs.
- Each engine is its own product and runs without `evcore`.
- `backend/go.mod` pins the version of each engine program in the package, with a
  `tool` line. To ship a new version, change it there.
- The package depends on what the distribution has, and holds only what it does
  not have. Each component can be replaced by one of the operator.

## Who owns what

| Data or job | Owner |
| --- | --- |
| Stations, credentials, protocol state | OCPP engine |
| Parties, OCPI credentials tokens, endpoints | OCPI engine |
| Sites, tokens, tariffs, sessions, charge detail records | CSMS |
| Users, passwords, who has which role | The OpenID Connect provider: Zitadel, or one of the operator |
| What a role allows | CSMS |
| Install, settings, upgrade, service control | This package |

## The package

```mermaid
flowchart LR
  station["Charging station"] --> gateway["evcore-ocpp-gateway"]
  gateway -- "queue in Valkey" --> core["evcore-ocpp"]
  core -- "Decider" --> csms["evcore-csms"]
  core -- "Events" --> csms
  browser["Browser"] --> csms
  csms -- "Sign-in" --> zitadel["evcore-zitadel, a package of its own"]
  csms -- "database evcore" --> database[("PostgreSQL")]
  zitadel -- "database evcore-zitadel" --> database
```

- **One settings file.** `/etc/evcore/evcore.env` holds the settings of every
  service. The programs already read environment variables.
- **One database.** The engine and the CSMS share the database `evcore`. The
  CSMS keeps its tables in a schema of its own.
- **Secrets stay apart.** The install makes a random token for the engine API. It,
  and the secret of the CSMS at its provider, go only to the services that need
  them.
- **Two users.** The engine and the CSMS run as the system user `evcore`.
  PostgreSQL has its own, `evcore-postgres`, so no other service can read its
  files. Each signs in to PostgreSQL through the local socket without a
  password, and only to the database with its own name.
- **The programs are in `/usr/lib/evcore`.** They are services, not commands.
- **It conflicts with the package `ocpp`.** Both run the same engine on the
  same ports.

## PostgreSQL

- **It comes from the distribution**, as a dependency of the package. So its
  security fixes come from there too, without a release of `evcore`.
- **PostgreSQL 16 or later.** Ubuntu 24.04 has 16 and Debian 13 has 17, so the
  host needs no other repository.
- **EVCore runs a server of its own** with these programs, as the service
  `evcore-postgresql`. It has its own data in `/var/opt/evcore/postgresql` and
  its own socket, and listens on no port. So EVCore never changes the settings
  or the data of a server that other programs use.
- **`/usr/lib/evcore/postgresql` finds the programs**, because each distribution
  has them in another folder. The folder of the data has the major version in its
  name. While that version is installed, EVCore stays on it, also next to a
  later one.
- **The sort order does not depend on the C library of the host**, so an upgrade
  of the host cannot damage an index. It is the built-in C.UTF-8, and C on
  PostgreSQL 16, which does not have it.
- **The operator tunes it** in `postgresql.conf` in the data folder. The
  settings that EVCore needs are in the service, and win.
- **An upgrade to another major version is a step of the operator**, with an
  export and an import. The README has the commands.
- **SELinux stays on.** The policy of Red Hat limits PostgreSQL and Valkey to
  their own folders. The `.rpm` adds a small module to it, `evcore.cil`, which
  gives the folders of EVCore the same labels.

## Valkey

- **The engine needs a queue server** between the core and the gateways: Valkey
  or Redis. The package depends on the Valkey of the distribution.
- **EVCore runs a server of its own** with this program, as the service
  `evcore-queue`. It listens on a socket only, and only the user `evcore` can
  open it.
- **It loses no message in a restart or a power cut.** Each message is in
  `/var/lib/evcore/queue` before the sender gets its answer. Valkey never
  deletes a message to free memory.
- **Another server works too.** Set `OCPP_QUEUE_URL` and run `evcore-setup`.

## The CSMS

- **One program, `csms`.** Without arguments it brings its tables up to date
  and serves. With arguments it runs one command on the same database, such as
  `csms token list`. `evcore-csms` runs it with the settings of the package.
- **The engine asks, the CSMS decides.** The Decider answers for OCPP 1.6 and
  2.0.1 from one token table.
- **A failure is not an answer.** When the token table fails, the Decider
  returns an error and the engine applies the fallback of the specification.
- **Its tables are in the schema `csms`.** The migrations run at each start,
  one at a time under an advisory lock.

The Go module is in `backend/`:

| Package | What it holds |
| --- | --- |
| `cmd/csms` | The settings, the start, the stop and the commands |
| `internal/token` | What a token is, and when it may charge |
| `internal/decider` | The answers to the engine, one package for each OCPP version |
| `internal/certificate` | The certificate authority of the stations, and the renewal |
| `internal/session` | The charging sessions, with one adapter for each OCPP version |
| `internal/postgres` | The migrations and the queries. sqlc generates `gen` |
| `internal/api` | The JSON API, and its contract `openapi.yaml` |
| `internal/station` | The stations of the engine, in one form for every OCPP version |
| `internal/site` | What a site is |
| `internal/audit` | What the audit log holds |
| `internal/enumtext` | The words of OCPP 2.0.1 for its enumerations |
| `internal/signin` | The sign-in with OpenID Connect |
| `internal/user` | Who a user is, the permissions and the roles |
| `internal/access` | What the user of a request may do |
| `internal/web` | The answers to a browser, and the way to the pages of the provider |

### Charging sessions

- **A session is one transaction**, in the same form for every OCPP version.
  An adapter turns the events of its version into sessions.
- **They come from the Events API**, not from the Decider, so a slow table
  never delays a station.
- **A restart loses nothing and counts nothing twice.** `csms` saves the id of
  the last event in the same transaction as the session. Each event adds only
  what is new, so the same event twice gives the same session.
- **The energy is the last reading minus the first one**, in whole Wh, of the
  register `Energy.Active.Import.Register` at the outlet. The engine keeps the
  exact values. OCPP 2.0.1 has no field for the reading at the start, so a
  station that sends none there reports too little energy.
- **One bad event does not stop the others.** `csms` skips an update that the
  database can never take, and logs the id of its event.
- **A transaction that a station never ends stays open.**
- **`csms` reads the one event stream of the engine once for each OCPP version.**
  Each adapter keeps its own place in the stream, and passes over the events of
  the other versions. So an upgrade goes on from the places that an older
  version saved.
- **`csms` uses the package `engineapi` of `tcsms`** for the
  connection to the engine, with its token and TLS.

### Station certificates

- **They are optional.** Without an authority, `csms` rejects each request of a
  station for a certificate, and there is no port with TLS.
- **A second gateway serves TLS**, on port 9443, because one gateway serves one
  port. Both use the same database. So an operator moves one station at a time.
- **The authority is a key on this host, or one of the operator.** `csms
  authority create` makes it, valid for ten years, with the certificates of the
  gateway: one with an ECDSA key and one with an RSA key, because stations
  support different ones.
- **Only `csms` reads the key of the authority.** The gateways face the network
  and run as the same user, so the key belongs to a group that only the service
  of `csms` has.
- **The engine checks who a station is.** A certificate of a station has the
  serial number and the organization that the engine has for it. `csms` signs no
  other request. The package `renewal` of `tcsms` does this.
- **A certificate of a station is valid for one year.** `csms` asks the station
  for a new request 30 days before the end, and again every six hours until it
  comes. It keeps the end of each certificate that the station accepted.
- **Not there yet: revocation.** The gateway and the engine read no revocation
  list. A deleted station, or one with another subject, may not connect.

## The API

- **One API for the web site and for other programs**, under `/api/v1`. The
  contract comes first: `openapi.yaml` in `internal/api`. A test compares every
  call and every answer with it.
- **The engine owns the stations.** The CSMS reads them there at each call, and
  adds only the site.
- **An OCPP command has the words of OCPP 2.1**, for a station of every version.
  The engine translates it to the version of the station. A command that only
  OCPP 1.6 has, such as `ChangeConfiguration`, keeps its own form. The payload
  is the one of the specification, so the API needs no change for a new command.
  The package `commandapi` of `tcsms` does this.
- **Each call needs one permission**, which the contract names in
  `x-permission`. See [Users, roles and permissions](#users-roles-and-permissions).
- **Every change is in the audit log**, also one that fails. `csms` writes the
  entry before the change and adds the status after it. Without the entry,
  there is no change. An entry without a status is a change that `csms` did not
  finish.
- **The audit log has no request bodies**, because they can hold passwords. It
  does not have the commands of the administrator of the host, `evcore-csms`.
- **The password of a new station is in one answer only.** The engine keeps a
  hash.
- **Other programs send an access token** of the OpenID Connect provider, with
  the audience of the API. `csms` checks it without a call to the provider, so a
  token of a program that an admin removed works until it ends. That is after
  five minutes with Zitadel, and after the time that another provider gives it.
- **An ID token does not open the API**, because it passes through the browser at
  a sign-out. It has the audience `csms`. Zitadel adds the audience of the API,
  so `csms` refuses each token with its own audience, a nonce or the hash of an
  access token.

## The web site

- **SvelteKit in strict TypeScript, in `frontend/`.** The build turns each
  page into static files. `csms` serves them from `/usr/share/evcore/web`, so
  the host needs no Node.
- **The files are apart from the program.** The Go code compiles and tests
  without Node, and the frontend without Go.
- **The browser runs only the scripts of the build.** Each page has a content
  security policy with the hash of its inline script, and loads nothing from
  another host.
- **The types come from the API contract.** `npm run generate` writes
  `frontend/src/lib/contract.ts`, and CI fails when it is out of date.
- **The lists that a station changes ask for news every five seconds**, while
  the user sees the page.
- **A user sees only the pages and the buttons that they may use.** That is a
  help, not the protection: the API checks each call.
- **It listens on `127.0.0.1:8081`** until the operator sets a certificate or a
  proxy.
- **TypeScript stays at version 6** until typescript-eslint, which checks the
  code, supports 7.

## The website

- **`website/` is SvelteKit too, apart from `frontend/`.** Its pages share a
  header, a footer and a style. The package does not have it, and the
  documentation stays in this repository.
- **The pages are HTML and CSS.** The menus are popovers of the browser.
  The only scripts are `static/analytics.js` and `static/menu.js`, which closes
  a menu after a link to a section of the same page.
- **Its pictures come from the real screens**, with sample data.
- **It measures a visit only after the visitor accepts.** Before that, and after
  a refusal, it loads nothing from another host and sets no cookie, as the cookie
  guide of the Spanish data protection agency (AEPD) asks. So a visitor who
  refuses is not counted. Consent for advertising is always denied.
- **It counts only on `evcore.co`**, so a copy on another host does not.
- **It says what is missing.** A feature that does not work yet is on the page
  Roadmap only, or the text says that it comes later.

Google Analytics counts the pages, the scrolls, the downloads and the links to
other sites by itself. The site also sends these events, and the page Privacy
names what they hold:

| Event | Parameters | When |
| --- | --- | --- |
| `click_link` | `link_text`, `link_url`, `link_place` | The visitor follows a link |
| `open_github` | The same | The link goes to a repository of EVCore |
| `open_menu` | `menu_name` | A menu of the header opens |
| `read_section` | `section_name` | The title of a section is on the screen for a second |
| `copy_code` | `code_text`, the first line | The visitor copies code |

`open_github` and `copy_code` are key events in the property. A new parameter
needs a custom dimension there.

## Sign-in

- **`csms` does the sign-in, not the page.** It uses OpenID Connect with an
  authorization code and PKCE. The tokens of the provider stay in the
  database, and the browser gets a random cookie that no script can read. The
  database has only the hash of the cookie.
- **`csms` asks the provider about a user again every five minutes**, also when
  its tokens are good for a day. So a new role, or a user that an admin disabled,
  reaches an open page. That needs two things from the provider: a refresh token,
  and a new ID token in the answer to it. Without the first, a change counts when
  the token ends. Without the second, a new role counts at the next sign-in.
- **A failure of the provider is not a sign-out.** The page says that EVCore
  does not answer, and the login stays.
- **Charging does not need the provider.** The Decider answers without it.
- **`csms` uses only the OpenID Connect standard**, and no API of one product. So
  an operator can change the provider with the settings alone.

### Users, roles and permissions

- **The provider has the users and who has which role. EVCore has what a role
  allows**, in the table `csms.role`. The permissions belong to the calls of
  EVCore, so they change with its code. The provider only has to send the
  names of the roles.
- **The engine does not know the sites.** For a role with some sites, `csms`
  reads the ids of the stations from `csms.station_site` and asks the engine for
  each one.
- **`csms` reads what a role allows at each request**, so a change counts at once.
  It learns who has the role at the next confirmation by the provider, after
  five minutes at most with Zitadel and Keycloak. So does a program, with its next
  token.
- **There is no page for the users in EVCore.** Each provider has one already, so
  EVCore has a link to it. The API has no call for the users either: a program
  uses the API of the provider.
- **A permission to change something comes with what its screen reads.**
  `tokens.write`, for example, includes `tokens.read`.
- **The built-in roles do not change**, so there is always one that allows
  everything, and an upgrade can add permissions to them.
- **Nobody gets more rights than somebody gave them.** A caller needs every
  permission of a role to change it. Who gives a role to a user is a right at the
  provider, and EVCore cannot limit it.
- **`csms` has no right at the provider.** It signs users in, and no more. So who
  reads its secret cannot make an admin.
- **A role counts for every site, or for some.** The sites are a part of the
  role, not of the user. So a program and a user of another provider can have
  such a role too, and one name tells all.
- **What a user may not see does not exist for them.** A station at another
  site gives 404, the same as one that is not there. A user who sees a station
  but may not change it gets 403.
- **A station without a site needs a role for every site.** A new station that
  nobody put in a site must not reach the wrong user.
- **A session belongs to the site where its station is now.** After a move, the
  users of the new site see the old sessions, and the ones of the old site do
  not. A session of a deleted station needs a role for every site.
- **A role loses a site that somebody deletes.** Without its last site, it allows
  nothing. It never becomes a role for every site.

### Zitadel, the default provider

- **Zitadel is small and complete.** It is one program of 180 MB without Java, and
  needs about a quarter of a gigabyte of memory. It has the pages for the users,
  second factors and programs.
- **It is in a package of its own**,
  [evcore-zitadel](https://github.com/evcorehq/evcore-zitadel), because its licence
  is AGPL-3.0. `evcore` recommends that package and does not need it, so an
  operator who does not accept the licence leaves it out. A security fix of
  Zitadel needs a release of that package only.
- **That package writes `/etc/evcore/sign-in.env`**, with the settings below for
  its Zitadel. The settings in `evcore.env` win.
- **One address for the browser.** `csms` forwards the pages of Zitadel, as
  `EVCORE_OIDC_PROXY_ADDRESS` and `EVCORE_OIDC_PROXY_PATHS` say. So the operator
  sets up TLS once. `csms` also talks to Zitadel there, without the way through
  the public address.

### A provider of your own

Set `EVCORE_OIDC_ISSUER`, `EVCORE_OIDC_CLIENT_ID` and
`EVCORE_OIDC_CLIENT_SECRET` in `/etc/evcore/evcore.env`, and run
`sudo evcore-setup`. `EVCORE_OIDC_USERS_URL` adds the link **Users** to the web
site. The provider needs:

- the redirect address `<EVCORE_PUBLIC_URL>/auth/csms/callback`, and
  `<EVCORE_PUBLIC_URL>/auth/csms/signed-out` after a sign-out;
- a claim with the roles in the ID token: `admin`, `operator`, `viewer` or the
  name of a role of your own. It is a list, or an object with a name for each
  role. `EVCORE_OIDC_ROLES_CLAIM` says which claim;
- the claim `preferred_username`, for the name on the page;
- a refresh token. Without one, a user signs in again when the first token
  ends. Some providers give one only for the scope `offline_access`, which goes
  in `EVCORE_OIDC_SCOPES`. The answer to it needs a new ID token, or a new role
  counts only at the next sign-in;
- for other programs, access tokens that are signed JWTs, with the audience in
  `EVCORE_OIDC_API_AUDIENCE` and the same claim with the roles. Give them a
  short life: `csms` accepts such a token until it ends.

A test signs in with a real provider, changes the role, signs out, disables the
user and calls the API as a program. It runs with these three:

| Setting | Keycloak | Zitadel | Auth0 |
| --- | --- | --- | --- |
| `EVCORE_OIDC_ISSUER` | `https://<host>/realms/<realm>` | `https://<host>` | `https://<domain>/` |
| `EVCORE_OIDC_API_AUDIENCE` | `csms-api` | The ID of the project | The identifier of the API |
| `EVCORE_OIDC_ROLES_CLAIM` | Not set | `urn:zitadel:iam:org:project:<ID of the project>:roles` | `https://evcore.example/roles` |
| `EVCORE_OIDC_SCOPES` | Not set | `openid profile offline_access` | `openid profile offline_access` |

- **Keycloak** needs a mapper that puts the realm roles in the claim `roles` of
  the ID token, and one that puts `csms-api` in the audience of the access
  tokens of a program.
- **Zitadel** needs "User roles inside ID token" in the application, "Assert
  roles on authentication" in the project, and JWT as the access token type of a
  program. A program asks for the scopes
  `urn:zitadel:iam:org:project:id:<ID of the project>:aud` and
  `urn:zitadel:iam:org:projects:roles`.
- **Auth0** needs an application of the type Regular Web Application with the
  grant "Refresh Token", and an API with the signing algorithm RS256. A new
  application takes the users of every connection of the account: turn off the
  ones that EVCore doesn't need. Two
  Actions put the roles into the tokens:
  [auth0-login.js](../backend/internal/signin/testdata/auth0-login.js) at the
  trigger `post-login`, and
  [auth0-program.js](../backend/internal/signin/testdata/auth0-program.js) at
  `credentials-exchange`. They work on the free plan, which has no roles of its
  own.

## Next steps

Each step gives a package that installs and works.

1. The package, with the engine. Done.
2. The CSMS. Its token table, its Decider and the database in the package are
   done. So are the sign-in, with Zitadel or another provider, the charging
   sessions, the JSON API, the screens, the certificates of the stations, and the
   roles with their permissions, for every site or for some.
   Next: the rest of optional zero trust. That is one switch for each install, a
   second factor for each user, and a private network between hosts.
3. Tariffs, and a charge detail record for each finished session.
4. The OCPI engine joins the package, and the CSMS gives it the locations,
   sessions, tariffs and records.
5. OCPP 2.1, when the engine serves it.
6. OpenADR and more protocols, one engine at a time.
