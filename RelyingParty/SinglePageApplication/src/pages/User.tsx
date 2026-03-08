import {useEffect} from "react";
import {IonContent, IonPage} from "@ionic/react";

import {
    deleteSessionAsync,
    fetchUserAsync,
    type UserResponse
} from "../lib/BackendForFrontendClient.ts";
import {type IComponentInterface} from "../lib/IComponentInterface.ts";
import {log} from "../lib/Logging.ts";
import {
    ACTION_SET_USER_ERROR_MESSAGE,
    ACTION_SET_USER_RESPONSE
} from "../lib/State.ts";

const INDENTATION_SPACES: number = 2;

export const User = ({state, dispatchState}: IComponentInterface) => {
    useEffect(() => {
        const loadUser = async (): Promise<void> => {
            try {
                const response: UserResponse = await fetchUserAsync();
                log(loadUser.name, response);
                dispatchState({type: ACTION_SET_USER_RESPONSE, payload: response});
            } catch (error: unknown) {
                const message: string = error instanceof Error ? error.message : String(error);
                log(loadUser.name, message);
                dispatchState({type: ACTION_SET_USER_ERROR_MESSAGE, payload: message});
            }
        };
        loadUser();
    }, []);

    const onLogoutClick = async (): Promise<void> => {
        try {
            await deleteSessionAsync();
            window.location.reload();
        } catch (error: unknown) {
            const message: string = error instanceof Error ? error.message : String(error);
            log(onLogoutClick.name, message);
            dispatchState({type: ACTION_SET_USER_ERROR_MESSAGE, payload: message});
        }
    };

    return (
        <IonPage>
            <IonContent>
                <div style={{padding: "1rem"}}>
                    <h1>User Identity</h1>
                    {state.userErrorMessage !== null && (
                        <div style={{color: "red"}}>
                            <p>{state.userErrorMessage}</p>
                        </div>
                    )}
                    {state.userResponse !== null && (
                        <div>
                            <h2>Subject</h2>
                            <p>{state.userResponse.subject}</p>
                            <h2>Session Status</h2>
                            <p>{state.userResponse.session_status}</p>
                            <h2>Primary Claims</h2>
                            <pre>{JSON.stringify(state.userResponse.primary_claims, null, INDENTATION_SPACES)}</pre>
                            <h2>Supplemental Claims</h2>
                            <pre>{JSON.stringify(state.userResponse.supplemental_claims, null, INDENTATION_SPACES)}</pre>
                        </div>
                    )}
                    {state.userResponse === null && state.userErrorMessage === null && (
                        <p>Loading...</p>
                    )}
                    <button
                        type="button"
                        onClick={onLogoutClick}
                        style={{marginTop: "1rem"}}
                    >
                        Log out
                    </button>
                </div>
            </IonContent>
        </IonPage>
    );
};
