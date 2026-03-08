interface IIdentifiesUser {
    user_identifier: string|null;
}

interface ISession extends IIdentifiesUser {
    identifier: string|null;
}

export const session: ISession = {
    identifier: null,
    user_identifier: null,
};

export function endSession(): void {
    session.identifier = null;
    session.user_identifier = null;
}

export const startSession = ({ user_identifier }:IIdentifiesUser): string => {
    session.identifier = crypto.randomUUID();
    session.user_identifier = user_identifier ?? null;
    return session.identifier;
}