/**
 * Proxy configuration for local development
 * entryPath: The path to the API on the react app ex. /api
 * proxy: The URL to proxy the requests
 */
const tenantSubdomain = "mayo02192026";
const tenantId = "308338e7-cf8d-49a3-a0a9-b41659a6b0e9";

const config = {
  localApiPath: "/api",
  port: 3001,
  proxy: `https://${tenantSubdomain}.ciamlogin.com/${tenantId}`,
};

module.exports = config;
