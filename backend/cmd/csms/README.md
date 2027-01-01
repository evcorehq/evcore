# csms

```sh
go install github.com/evcorehq/evcore/backend/cmd/csms@latest
```

Command csms is the Charging Station Management System of EVCore.

```text
csms                              serve
csms token set [flags] ID         add a token, or replace it
csms token remove ID              remove a token
csms token list                   print every token
csms session list                 print the last 50 charging sessions
csms authority create FOLDER HOST make a certificate authority
```

It serves the Decider of the OCPP engine, for OCPP 1.6 and 2.0.1: the engine
asks it whether a token may charge. It follows the events of the engine, to keep
the charging sessions. It also serves the web site and the JSON API. It reads
its settings from the environment:

```text
OCPP_DATABASE_URL            Required. The database: PostgreSQL 16 or
                             later.
OCPP_DECIDER_LISTEN_ADDRESS  Where the Decider listens. Default
                             127.0.0.1:8082.
OCPP_API_TOKEN               Required to serve. The token of the engine
                             API.
OCPP_ENGINE_API_ADDRESS      The engine API. Default
                             OCPP_API_LISTEN_ADDRESS, or 127.0.0.1:8080.
OCPP_ENGINE_API_CA_FILE      The CAs that signed the certificate of the
                             engine API. Default none: no TLS.
EVCORE_WEB_LISTEN_ADDRESS    Where the web site listens. Default
                             127.0.0.1:8081.
EVCORE_WEB_TLS_CERT_FILE     The certificate and the key of the web
EVCORE_WEB_TLS_KEY_FILE      site. Default none: HTTP without TLS.
EVCORE_WEB_DIR               The files of the web site. Default
                             /usr/share/evcore/web.
EVCORE_PUBLIC_URL            The address of the web site in the browser,
                             without a path. Default
                             http://localhost:8081.
EVCORE_OIDC_ISSUER           The OpenID Connect provider that signs the
                             users in. Default none: nobody can sign in.
EVCORE_OIDC_CLIENT_ID        The name of this program there. Default csms.
EVCORE_OIDC_CLIENT_SECRET    Its secret there. Required with a provider.
EVCORE_OIDC_API_AUDIENCE     The audience of the access tokens that
                             other programs send. Default csms-api.
EVCORE_OIDC_ROLES_CLAIM      The claim of a token with the roles: a list,
                             or an object with a name for each role.
                             Default roles, and the realm_access of
                             Keycloak.
EVCORE_OIDC_SCOPES           What the sign-in asks for, with spaces
                             between. Default "openid profile". Add
                             offline_access when the provider gives a
                             refresh token only with it.
EVCORE_OIDC_USERS_URL        The page of the provider that manages the
                             users. The web site has a link to it. Default
                             none.
EVCORE_OIDC_PROXY_ADDRESS    The host and the port of a provider on this
EVCORE_OIDC_PROXY_PATHS      host, and the starts of the paths that the
                             web site forwards to it, with spaces between.
                             Then the address of the web site is the one
                             of the provider too. Default none.
EVCORE_STATION_CA_CERT_FILE  The certificate authority that signs the
EVCORE_STATION_CA_KEY_FILE   certificates of the stations, and its key.
                             Default none: a station that asks for a
                             certificate gets none.
OCPP_LOG_LEVEL               debug, info (the default), warn or error.
```

This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
