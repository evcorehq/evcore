// Runs when a program gets an access token. The role of a program is in the
// metadata of its application: {"role": "operator"}.
exports.onExecuteCredentialsExchange = async (event, api) => {
  const { role } = event.client.metadata;
  if (role) {
    api.accessToken.setCustomClaim("https://evcore.example/roles", [role]);
  }
};
