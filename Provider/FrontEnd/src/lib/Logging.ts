import {SEPARATOR_LINE_FEED, SEVERITY_LEVEL_ERROR, SEVERITY_LEVEL_INFORMATION, UNKNOWN} from "./Constants.ts";
import {isError, textualize, toArray} from "./Utilities.ts";
import {session} from "./Session.ts";
import {getApplicationInsights} from "./Telemetry.ts";
import {ApplicationInsights} from "@microsoft/applicationinsights-web";

type EmissionFunction = {(...data: any[]): void};

const composeLogSessionPrefix = ():string|null => {
    if (session?.identifier) {
        const sessionIdentifier = session.identifier;
        const userIdentifier = session.user_identifier ?? UNKNOWN;
        return `[session=${sessionIdentifier} user=${userIdentifier}]`;
    }
    return null;
};

const doLog = (
    value: any,
    emissionFunction: EmissionFunction,
    fallbackFunction: EmissionFunction,
    severityLevel: number,
    ...optionalParameters: any[]
) => {
    const values: any[] = [...toArray(value), ...toArray(optionalParameters)];
    if (values) {
        try {
            const text:string = values.map(
                textualize
            ).filter(
                item => item != null
            ).join(
                SEPARATOR_LINE_FEED
            ).trim();
            if (text) {
                const timestamp: string = `[${new Date().toISOString()}]`;
                const sessionPrefix: string|null = composeLogSessionPrefix();
                const prefix: string = sessionPrefix ? `${timestamp} ${sessionPrefix}` : `${timestamp}`;
                emissionFunction(prefix, text);

                trace(text, values, severityLevel);
            }
        }
        catch (exception) {
            fallbackFunction(`${value} ${exception}`);
        }
    }
};

export const log = (value: any, ...optionalParameters: any[]): void => doLog(
    value,
    console.info,
    console.warn,
    SEVERITY_LEVEL_INFORMATION,
    ...optionalParameters
);

const trace = (message:string, values: any[], severityLevel:number):void => {
    try {
        const applicationInsights: ApplicationInsights|null = getApplicationInsights();
        if (applicationInsights) {
            const exceptionValue: Error|undefined = values.find(
                item => isError(item)
            );
            const callStack: string|undefined = new Error().stack?.slice(Error.name.length);
            const properties: object = {
                callStack,
                session: session?.identifier ?? undefined,
                user: session?.user_identifier ?? undefined,
            };

            if (severityLevel === SEVERITY_LEVEL_ERROR && exceptionValue) {
                applicationInsights.trackException({
                    exception: exceptionValue,
                    severityLevel: severityLevel,
                    properties: {
                        message: message,
                        ...properties,
                    }
                });
            }
            else {
                applicationInsights.trackTrace({
                    message: message,
                    severityLevel: severityLevel,
                    properties: properties,
                });
            }
        }
    }
    catch {
        //
    }
};