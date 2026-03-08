import React, {useEffect, useReducer} from "react";
import { IonApp } from "@ionic/react";
import {
    ACTION_SESSION_COMPLETE,
    initializeState,
    reduceState
} from "./lib/State.ts";
import {fetchSessionStatusAsync, type SessionStatusResponse} from "./lib/BackendForFrontendClient.ts";
import {log} from "./lib/Logging.ts";
import {Login} from "./pages/Login.tsx";
import {User} from "./pages/User.tsx";

const SESSION_STATUS_COMPLETE: string = "complete";

const App: React.FC = () => {
    const [state, dispatchState] = useReducer(reduceState, undefined, initializeState);

    useEffect(() => {
        const checkExistingSession = async (): Promise<void> => {
            try {
                const statusResponse: SessionStatusResponse = await fetchSessionStatusAsync();
                log(checkExistingSession.name, statusResponse);
                if (statusResponse.session_status === SESSION_STATUS_COMPLETE) {
                    dispatchState({type: ACTION_SESSION_COMPLETE, payload: statusResponse.session_status});
                }
            } catch {
                // No existing session cookie; remain on Login page.
            }
        };
        checkExistingSession();
    }, []);

    const sessionIsComplete: boolean = state.sessionStatus === SESSION_STATUS_COMPLETE;

    return (
        <IonApp>
            {sessionIsComplete
                ? <User state={state} dispatchState={dispatchState}/>
                : <Login state={state} dispatchState={dispatchState}/>
            }
        </IonApp>)
};
export default App;
