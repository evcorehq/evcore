# user

```go
import "github.com/evcorehq/evcore/backend/internal/user"
```

Only this module can import this package.

Package user holds who works with the CSMS, and what each one may do.

A [User] signed in. An [Account] is a person that EVCore signs in itself, and a
[Program] is another program that calls the API. A [Role] is a name for some
[Permissions]. Some roles are always there: see [BuiltInRoles]. An operator
makes others with [NewRole].

A permission to change something includes the permission to read it: see
[NewPermissions].

## Example

Give the permissions of a role. Who changes the sites has to read them, so that
permission comes with it.

```go
allowed, err := user.NewPermissions([]string{"sites.write"})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(allowed)
fmt.Println(allowed.Include(user.ReadSites))
fmt.Println(allowed.Include(user.ReadStations))
```

Output:

```text
[sites.read sites.write]
true
false
```

## Reference

| Name | What it is |
| --- | --- |
| [`NewName`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#NewName) | NewName returns the name of an account or a program in lower case, or ErrInvalid. |
| [`Account`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Account) | Account is a person that EVCore signs in itself. |
| [`Permission`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Permission) | Permission lets a user do one kind of thing. |
| [`ReadStations`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ReadStations) | The permissions. |
| [`WriteStations`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#WriteStations) | WriteStations adds and deletes stations, and sets their site. |
| [`SecureStations`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#SecureStations) | SecureStations changes the security profile, the password and the certificate of a station. |
| [`CommandStations`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#CommandStations) | CommandStations sends every OCPP command. |
| [`ControlCharging`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ControlCharging) | ControlCharging starts and stops charges, and unlocks connectors. |
| [`ReadSites`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ReadSites) | The permissions. |
| [`WriteSites`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#WriteSites) | The permissions. |
| [`ReadTokens`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ReadTokens) | The permissions. |
| [`WriteTokens`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#WriteTokens) | The permissions. |
| [`ReadSessions`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ReadSessions) | The permissions. |
| [`ReadAudit`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ReadAudit) | The permissions. |
| [`ReadUsers`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ReadUsers) | ReadUsers reads the users and the roles. |
| [`WriteUsers`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#WriteUsers) | The permissions. |
| [`WriteRoles`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#WriteRoles) | The permissions. |
| [`Permissions`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Permissions) | Permissions are a set, in the order of AllPermissions. |
| [`AllPermissions`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#AllPermissions) | AllPermissions returns every permission. |
| [`NewPermissions`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#NewPermissions) | NewPermissions returns the set of the names, and of what comes with them. |
| [`Profile`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Profile) | Profile is what a user manager can change in an Account. |
| [`Program`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Program) | Program is another program that calls the API with a token of its own. |
| [`Role`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Role) | Role is a name for some permissions. |
| [`BuiltInRoles`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#BuiltInRoles) | BuiltInRoles returns the roles that are always there. |
| [`Held`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Held) | Held returns the roles with the names. |
| [`NewRole`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#NewRole) | NewRole returns a role of the operator, or ErrInvalid. |
| [`Scope`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Scope) | Scope is where a role counts. |
| [`Everywhere`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Everywhere) | Everywhere returns the scope with every site. |
| [`NewScope`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#NewScope) | NewScope returns the scope with the sites, or ErrInvalid when there is none. |
| [`User`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#User) | User is a person that signed in, or a program with an access token. |
| [`RoleAdmin`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#RoleAdmin) | The names of the roles that are always there. |
| [`RoleOperator`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#RoleOperator) | The names of the roles that are always there. |
| [`RoleViewer`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#RoleViewer) | The names of the roles that are always there. |
| [`NoSite`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#NoSite) | NoSite is the site of what belongs to none, such as a new station. |
| [`ErrNotFound`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ErrNotFound) | ErrNotFound reports that there is no such user or role. |
| [`ErrInvalid`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ErrInvalid) | ErrInvalid reports a user or a role that cannot exist. |
| [`ErrForbidden`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ErrForbidden) | ErrForbidden reports a change that the rights of the caller do not allow. |
| [`ErrConflict`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#ErrConflict) | ErrConflict reports a change that what is there does not allow. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Account]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Account
[BuiltInRoles]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#BuiltInRoles
[NewPermissions]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#NewPermissions
[NewRole]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#NewRole
[Permissions]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Permissions
[Program]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Program
[Role]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#Role
[User]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/user#User
