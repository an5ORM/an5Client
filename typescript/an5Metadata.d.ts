import type { RelationDef } from "@an5/orm";
export declare const contractVersion = "1.0.0";
export declare const modelToTable: Record<string, string>;
export declare const modelDescriptions: Record<string, string | undefined>;
export declare const modelFields: Record<string, Record<string, {
    ts: string;
    sql: string;
    isId?: boolean;
    description?: string;
}>>;
export declare const relationMap: Record<string, Record<string, RelationDef>>;
