import { An5ClientKnownRequestError as An5KnownError } from "@an5/orm";
export declare namespace An5 {
    const An5ClientKnownRequestError: typeof An5KnownError;
    type An5ClientKnownRequestError = An5KnownError;
    type SortOrder = 'asc' | 'desc';
    type NullsOrder = 'first' | 'last';
    type SortOrderInput = {
        sort: SortOrder;
        nulls?: NullsOrder;
    };
    type QueryMode = 'default' | 'insensitive';
    type StringFilter = {
        equals?: string;
        in?: string[];
        notIn?: string[];
        lt?: string;
        lte?: string;
        gt?: string;
        gte?: string;
        contains?: string;
        startsWith?: string;
        endsWith?: string;
        not?: string | StringFilter;
        mode?: QueryMode;
    };
    type StringNullableFilter = {
        equals?: string | null;
        in?: (string | null)[];
        notIn?: (string | null)[];
        lt?: string;
        lte?: string;
        gt?: string;
        gte?: string;
        contains?: string;
        startsWith?: string;
        endsWith?: string;
        not?: string | StringNullableFilter | null;
        mode?: QueryMode;
    };
    type ListRelationFilter<T> = {
        some?: T;
        none?: T;
        every?: T;
    };
    type RelationFilter<T> = {
        is?: T | null;
        isNot?: T | null;
    };
    type NumberFilter = {
        equals?: number;
        in?: number[];
        notIn?: number[];
        lt?: number;
        lte?: number;
        gt?: number;
        gte?: number;
        not?: number | NumberFilter;
    };
    type IntFieldUpdateOperationsInput = {
        set?: number;
        increment?: number;
        decrement?: number;
        multiply?: number;
        divide?: number;
    };
    type FloatFieldUpdateOperationsInput = {
        set?: number;
        increment?: number;
        decrement?: number;
        multiply?: number;
        divide?: number;
    };
    type NumberNullableFilter = {
        equals?: number | null;
        in?: (number | null)[];
        notIn?: (number | null)[];
        lt?: number;
        lte?: number;
        gt?: number;
        gte?: number;
        not?: number | NumberNullableFilter | null;
    };
    type BooleanFilter = {
        equals?: boolean;
        not?: boolean | BooleanFilter;
    };
    type BooleanNullableFilter = {
        equals?: boolean | null;
        not?: boolean | BooleanNullableFilter | null;
    };
    type DateTimeFilter = {
        equals?: Date | string;
        in?: (Date | string)[];
        notIn?: (Date | string)[];
        lt?: Date | string;
        lte?: Date | string;
        gt?: Date | string;
        gte?: Date | string;
        not?: Date | string | DateTimeFilter;
    };
    type DateTimeNullableFilter = {
        equals?: Date | string | null;
        in?: ((Date | string) | null)[];
        notIn?: ((Date | string) | null)[];
        lt?: Date | string;
        lte?: Date | string;
        gt?: Date | string;
        gte?: Date | string;
        not?: Date | string | DateTimeNullableFilter | null;
    };
    type TransactionIsolationLevel = 'ReadUncommitted' | 'ReadCommitted' | 'RepeatableRead' | 'Serializable' | 'Snapshot';
    type TransactionOptions = {
        isolationLevel?: TransactionIsolationLevel;
        timeout?: number;
    };
    type An5MiddlewareParams = {
        model?: string;
        action: string;
        args: any;
        run: (args?: any) => Promise<any>;
    };
    type An5Middleware = (params: An5MiddlewareParams) => Promise<any>;
    type An5QueryEvent = {
        timestamp: Date;
        query: string;
        params?: Record<string, any>;
        duration: number;
        dialect: string;
    };
    type An5ErrorEvent = {
        timestamp: Date;
        query: string;
        params?: Record<string, any>;
        duration: number;
        dialect: string;
        error: Error;
        message: string;
    };
}
export interface TableClient<T, WhereInput = any, _Select = any, Include = any, CreateInput = any, UpdateInput = any, FindManyArgs = any, FindFirstArgs = any, FindUniqueArgs = any, CreateArgs = any, UpdateArgs = any, UpsertArgs = any, DeleteArgs = any, AggregateArgs = any, GroupByArgs = any, CreateManyArgs = {
    data: CreateInput[];
    skipDuplicates?: boolean;
}, CreateManyAndReturnArgs = {
    data: CreateInput[];
    skipDuplicates?: boolean;
    include?: Include;
    select?: _Select;
    omit?: any;
}, UpdateManyArgs = {
    where?: WhereInput;
    data: UpdateInput;
}, UpdateManyAndReturnArgs = {
    where?: WhereInput;
    data: UpdateInput;
    include?: Include;
    select?: _Select;
    omit?: any;
}> {
    findMany(args?: FindManyArgs): Promise<T[]>;
    vectorSearch(args: {
        vector?: number[];
        text?: string;
        take?: number;
        where?: WhereInput;
        include?: Include;
        vectorField?: string;
        distanceMetric?: 'cosine' | 'euclidean' | 'dot';
        vectorElementType?: 'float32' | 'float16' | 'uint8';
        vectorStrategy?: 'auto' | 'sqlite-vec' | 'udf' | 'sql' | 'memory';
        collection?: string;
        namespace?: string;
        efSearch?: number;
        maxDistance?: number;
        includeText?: boolean;
        rerank?: boolean;
        rerankingMethod?: string;
        rerankLambda?: number;
        rerankWeights?: Record<string, number>;
        alpha?: number;
        rrfK?: number;
    }): Promise<(T & {
        distance: number;
    })[]>;
    indexVectors(args?: {
        vectorField?: string;
        textField?: string;
        where?: WhereInput;
        take?: number;
        batchSize?: number;
        collection?: string;
        namespace?: string;
        upsert?: boolean;
    }): Promise<{
        indexed: number;
    }>;
    findFirst(args?: FindFirstArgs): Promise<T | null>;
    findFirstOrThrow(args?: FindFirstArgs): Promise<T>;
    findUnique(args?: FindUniqueArgs): Promise<T | null>;
    findUniqueOrThrow(args: FindUniqueArgs): Promise<T>;
    count(args?: {
        where?: WhereInput;
    }): Promise<number>;
    create(args: CreateArgs): Promise<T>;
    createMany(args: CreateManyArgs): Promise<{
        count: number;
    }>;
    createManyAndReturn(args: CreateManyAndReturnArgs): Promise<T[]>;
    update(args: UpdateArgs): Promise<T>;
    updateMany(args: UpdateManyArgs): Promise<{
        count: number;
    }>;
    updateManyAndReturn(args: UpdateManyAndReturnArgs): Promise<T[]>;
    delete(args: DeleteArgs): Promise<T>;
    deleteMany(args?: {
        where?: WhereInput;
    }): Promise<{
        count: number;
    }>;
    aggregate(args: AggregateArgs): Promise<any>;
    groupBy(args: GroupByArgs): Promise<any[]>;
    upsert(args: UpsertArgs): Promise<T>;
}
/**
 * A read-only client for a view block.
 *
 * The same query surface as TableClient without any write method, matching the
 * runtime ViewClient in @an5/adapters.
 */
export interface ViewClient<T, WhereInput = any, _Select = any, Include = any, FindManyArgs = any, FindFirstArgs = any, FindUniqueArgs = any, AggregateArgs = any, GroupByArgs = any> {
    findMany(args?: FindManyArgs): Promise<T[]>;
    vectorSearch(args: {
        vector?: number[];
        text?: string;
        take?: number;
        where?: WhereInput;
        include?: Include;
        vectorField?: string;
        distanceMetric?: 'cosine' | 'euclidean' | 'dot';
        vectorElementType?: 'float32' | 'float16' | 'uint8';
        vectorStrategy?: 'auto' | 'sqlite-vec' | 'udf' | 'sql' | 'memory';
        collection?: string;
        namespace?: string;
        efSearch?: number;
        maxDistance?: number;
        includeText?: boolean;
        rerank?: boolean;
        rerankingMethod?: string;
        rerankLambda?: number;
        rerankWeights?: Record<string, number>;
        alpha?: number;
        rrfK?: number;
    }): Promise<(T & {
        distance: number;
    })[]>;
    findFirst(args?: FindFirstArgs): Promise<T | null>;
    findFirstOrThrow(args?: FindFirstArgs): Promise<T>;
    findUnique(args?: FindUniqueArgs): Promise<T | null>;
    findUniqueOrThrow(args: FindUniqueArgs): Promise<T>;
    count(args?: {
        where?: WhereInput;
    }): Promise<number>;
    aggregate(args: AggregateArgs): Promise<any>;
    groupBy(args: GroupByArgs): Promise<any[]>;
}
