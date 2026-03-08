export const isError = (value:any) => {
    const result = value instanceof Error;
    return result;
};

export const isString = (value:any): boolean => {
    const result:boolean = typeof value === "string" || value instanceof String;
    return result;
};

export const textualize = (value:any):string => isString(value) || isError(value)
    ?   value
    :   JSON.stringify(value)

export const toArray = (value: any): any[] =>
    value == null
        ? []
        : typeof value === "string"
            ? [value]
            : Symbol.iterator in Object(value)
                ? [...value]
                : [value];