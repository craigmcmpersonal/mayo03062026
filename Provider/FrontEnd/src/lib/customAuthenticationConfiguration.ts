import {type CustomAuthConfiguration, LogLevel } from "@azure/msal-browser/custom-auth";

export const customAuthenticationConfiguration: CustomAuthConfiguration = {
    customAuth: {
        challengeTypes: ["password", "oob", "redirect"],
        authApiProxyUrl: "http://localhost:3001/api",
    },
    auth: {
        clientId: "fc7b16a6-1e1b-49f6-a235-ee924ab8c87f",
        authority: "https://mayo02192026.ciamlogin.com",
        redirectUri: "/",
        postLogoutRedirectUri: "",
        // @ts-expect-error navigateToLoginRequestUrl is not in BrowserAuthOptions but is needed at runtime
        navigateToLoginRequestUrl: false,
    },
    cache: {
        cacheLocation: "sessionStorage",
        // @ts-expect-error storeAuthStateInCookie is not in CacheOptions but is needed at runtime
        storeAuthStateInCookie: false,
    },
    system: {
        loggerOptions: {
            loggerCallback: (level: LogLevel, message: string, containsPii: boolean) => {
                if (containsPii) {
                    return;
                }
                switch (level) {
                    case LogLevel.Error:
                        console.error(message);
                        return;
                    case LogLevel.Info:
                        console.info(message);
                        return;
                    case LogLevel.Verbose:
                        console.debug(message);
                        return;
                    case LogLevel.Warning:
                        console.warn(message);
                        return;
                }
            },
        },
    },
};