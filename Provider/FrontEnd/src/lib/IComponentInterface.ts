import {type IAction, type IState} from "./State.ts";

export interface IComponentInterface {
    state: IState;
    dispatchState: React.ActionDispatch<[action: IAction]>;
}