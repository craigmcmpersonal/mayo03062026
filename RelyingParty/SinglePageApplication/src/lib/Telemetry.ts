import { ApplicationInsights } from "@microsoft/applicationinsights-web";
import { ClickAnalyticsPlugin } from "@microsoft/applicationinsights-clickanalytics-js";
import { ReactPlugin } from '@microsoft/applicationinsights-react-js';
import { createBrowserHistory } from "history";

// @ts-expect-error
const browserHistory = createBrowserHistory({ basename: '' });
const clickAnalyticsPlugin = new ClickAnalyticsPlugin();
const reactPlugin = new ReactPlugin();

const APPLICATION_INSIGHTS_CONFIGURATION_PROPERTY_AUTOMATIC_EXCEPTION_TRACKING = true;
const APPLICATION_INSIGHTS_CONFIGURATION_PROPERTY_DISABLE_TELEMETRY = false;
const APPLICATION_INSIGHTS_CONFIGURATION_PROPERTY_ENABLE_AUTO_ROUTE_TRACKING = true;
const CLICK_ANALYTICS_CONFIGURATION_PROPERTY_AUTO_CAPTURE = true;
const CLICK_ANALYTICS_CONFIGURATION_PROPERTY_USE_DEFAULT_CONTENT_NAME_OR_ID = true;

let applicationInsightsInstance: ApplicationInsights | null = null;
let initializationAttempted: boolean = false;

export const getApplicationInsights = () => applicationInsightsInstance;

export const tryInitializeTelemetry = () => {
    if (initializationAttempted) {
        return applicationInsightsInstance;
    }

    initializationAttempted = true;

    const connectionString = import.meta.env.VITE_APPLICATION_INSIGHTS_CONNECTION_STRING;

    if (!connectionString) {
        console.warn(`${tryInitializeTelemetry.name} ${false}`);
        return null;
    }

    try {
        const configuration = {
            config: {
                connectionString: connectionString,
                extensions: [clickAnalyticsPlugin, reactPlugin],
                extensionConfig: {
                    [clickAnalyticsPlugin.identifier]: {
                        autoCapture: CLICK_ANALYTICS_CONFIGURATION_PROPERTY_AUTO_CAPTURE,
                        dataTags: {
                            useDefaultContentNameOrId: CLICK_ANALYTICS_CONFIGURATION_PROPERTY_USE_DEFAULT_CONTENT_NAME_OR_ID,
                        },
                    },
                    [reactPlugin.identifier]: {history: browserHistory},
                },
                disableTelemetry: APPLICATION_INSIGHTS_CONFIGURATION_PROPERTY_DISABLE_TELEMETRY,
                enableAutoRouteTracking: APPLICATION_INSIGHTS_CONFIGURATION_PROPERTY_ENABLE_AUTO_ROUTE_TRACKING,
                enableUnhandledPromiseRejectionTracking: APPLICATION_INSIGHTS_CONFIGURATION_PROPERTY_AUTOMATIC_EXCEPTION_TRACKING,
            }
        };

        applicationInsightsInstance = new ApplicationInsights(configuration);
        applicationInsightsInstance?.loadAppInsights();

        return applicationInsightsInstance;
    }
    catch (exception) {
        console.error(`${tryInitializeTelemetry.name} ${exception}`);
        return null;
    }
};
