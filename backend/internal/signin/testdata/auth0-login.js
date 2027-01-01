// Runs at each sign-in and at each refresh. The roles of a user are in the
// app_metadata of the user: {"roles": ["operator"]}.
exports.onExecutePostLogin = async (event, api) => {
  const { user } = event;
  api.idToken.setCustomClaim("https://evcore.example/roles",
    user.app_metadata.roles ?? []);
  api.idToken.setCustomClaim("preferred_username", user.username);
};
