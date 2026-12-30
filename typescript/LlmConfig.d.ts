import { An5, TableClient } from './base';
export interface LlmConfig {
    id: string;
    provider: string;
    apiKey: string;
    model: string | null;
    endpoint: string | null;
    isActive: boolean;
    createdAt: Date;
    updatedAt: Date;
}
export type LlmConfigWhereInput = {
    AND?: LlmConfigWhereInput | LlmConfigWhereInput[];
    OR?: LlmConfigWhereInput[];
    NOT?: LlmConfigWhereInput | LlmConfigWhereInput[];
    id?: string | An5.StringFilter;
    provider?: string | An5.StringFilter;
    apiKey?: string | An5.StringFilter;
    model?: string | An5.StringNullableFilter | null;
    endpoint?: string | An5.StringNullableFilter | null;
    isActive?: boolean | An5.BooleanFilter;
    createdAt?: Date | string | An5.DateTimeFilter;
    updatedAt?: Date | string | An5.DateTimeFilter;
};
export type LlmConfigSelect = {
    id?: boolean;
    provider?: boolean;
    apiKey?: boolean;
    model?: boolean;
    endpoint?: boolean;
    isActive?: boolean;
    createdAt?: boolean;
    updatedAt?: boolean;
};
export type LlmConfigInclude = {};
export type LlmConfigCreateInput = {
    id?: string;
    provider: string;
    apiKey: string;
    model?: string | null;
    endpoint?: string | null;
    isActive?: boolean;
    createdAt?: Date | string;
    updatedAt?: Date | string;
};
export type LlmConfigUpdateInput = {
    provider?: string;
    apiKey?: string;
    model?: string | null;
    endpoint?: string | null;
    isActive?: boolean;
    createdAt?: Date | string;
    updatedAt?: Date | string;
};
export type LlmConfigScalarFieldEnum = 'id' | 'provider' | 'apiKey' | 'model' | 'endpoint' | 'isActive' | 'createdAt' | 'updatedAt';
export type LlmConfigOmit = {
    id?: boolean;
    provider?: boolean;
    apiKey?: boolean;
    model?: boolean;
    endpoint?: boolean;
    isActive?: boolean;
    createdAt?: boolean;
    updatedAt?: boolean;
};
export type LlmConfigOrderByInput = {
    id?: An5.SortOrder;
    provider?: An5.SortOrder;
    apiKey?: An5.SortOrder;
    model?: An5.SortOrder | An5.SortOrderInput;
    endpoint?: An5.SortOrder | An5.SortOrderInput;
    isActive?: An5.SortOrder;
    createdAt?: An5.SortOrder;
    updatedAt?: An5.SortOrder;
};
export type LlmConfigOrderByWithAggregationInput = LlmConfigOrderByInput & {
    _count?: An5.SortOrder | An5.SortOrderInput | {
        _all?: An5.SortOrder | An5.SortOrderInput;
        id?: An5.SortOrder | An5.SortOrderInput;
        provider?: An5.SortOrder | An5.SortOrderInput;
        apiKey?: An5.SortOrder | An5.SortOrderInput;
        model?: An5.SortOrder | An5.SortOrderInput;
        endpoint?: An5.SortOrder | An5.SortOrderInput;
        isActive?: An5.SortOrder | An5.SortOrderInput;
        createdAt?: An5.SortOrder | An5.SortOrderInput;
        updatedAt?: An5.SortOrder | An5.SortOrderInput;
    };
    _sum?: {};
    _avg?: {};
    _min?: {
        id?: An5.SortOrder | An5.SortOrderInput;
        provider?: An5.SortOrder | An5.SortOrderInput;
        apiKey?: An5.SortOrder | An5.SortOrderInput;
        model?: An5.SortOrder | An5.SortOrderInput;
        endpoint?: An5.SortOrder | An5.SortOrderInput;
        isActive?: An5.SortOrder | An5.SortOrderInput;
        createdAt?: An5.SortOrder | An5.SortOrderInput;
        updatedAt?: An5.SortOrder | An5.SortOrderInput;
    };
    _max?: {
        id?: An5.SortOrder | An5.SortOrderInput;
        provider?: An5.SortOrder | An5.SortOrderInput;
        apiKey?: An5.SortOrder | An5.SortOrderInput;
        model?: An5.SortOrder | An5.SortOrderInput;
        endpoint?: An5.SortOrder | An5.SortOrderInput;
        isActive?: An5.SortOrder | An5.SortOrderInput;
        createdAt?: An5.SortOrder | An5.SortOrderInput;
        updatedAt?: An5.SortOrder | An5.SortOrderInput;
    };
};
export type LlmConfigFindManyArgs = {
    where?: LlmConfigWhereInput;
    orderBy?: LlmConfigOrderByInput | LlmConfigOrderByInput[];
    cursor?: LlmConfigWhereInput;
    take?: number;
    skip?: number;
    distinct?: LlmConfigScalarFieldEnum | LlmConfigScalarFieldEnum[];
    include?: LlmConfigInclude;
    select?: LlmConfigSelect;
    omit?: LlmConfigOmit;
};
export type LlmConfigFindFirstArgs = {
    where?: LlmConfigWhereInput;
    orderBy?: LlmConfigOrderByInput | LlmConfigOrderByInput[];
    cursor?: LlmConfigWhereInput;
    skip?: number;
    distinct?: LlmConfigScalarFieldEnum | LlmConfigScalarFieldEnum[];
    include?: LlmConfigInclude;
    select?: LlmConfigSelect;
    omit?: LlmConfigOmit;
};
export type LlmConfigFindUniqueArgs = {
    where?: LlmConfigWhereInput;
    include?: LlmConfigInclude;
    select?: LlmConfigSelect;
    omit?: LlmConfigOmit;
};
export type LlmConfigCreateArgs = {
    data: LlmConfigCreateInput;
    include?: LlmConfigInclude;
    select?: LlmConfigSelect;
    omit?: LlmConfigOmit;
};
export type LlmConfigCreateManyArgs = {
    data: LlmConfigCreateInput[];
    skipDuplicates?: boolean;
};
export type LlmConfigCreateManyAndReturnArgs = {
    data: LlmConfigCreateInput[];
    skipDuplicates?: boolean;
    include?: LlmConfigInclude;
    select?: LlmConfigSelect;
    omit?: LlmConfigOmit;
};
export type LlmConfigUpdateArgs = {
    where: LlmConfigWhereInput;
    data: LlmConfigUpdateInput;
    include?: LlmConfigInclude;
    select?: LlmConfigSelect;
    omit?: LlmConfigOmit;
};
export type LlmConfigUpdateManyArgs = {
    where?: LlmConfigWhereInput;
    data: LlmConfigUpdateInput;
};
export type LlmConfigUpdateManyAndReturnArgs = {
    where?: LlmConfigWhereInput;
    data: LlmConfigUpdateInput;
    include?: LlmConfigInclude;
    select?: LlmConfigSelect;
    omit?: LlmConfigOmit;
};
export type LlmConfigUpsertArgs = {
    where: LlmConfigWhereInput;
    create: LlmConfigCreateInput;
    update: LlmConfigUpdateInput;
    include?: LlmConfigInclude;
    select?: LlmConfigSelect;
    omit?: LlmConfigOmit;
};
export type LlmConfigDeleteArgs = {
    where: LlmConfigWhereInput;
    include?: LlmConfigInclude;
    select?: LlmConfigSelect;
    omit?: LlmConfigOmit;
};
export type LlmConfigAggregateArgs = {
    where?: LlmConfigWhereInput;
    _count?: true | '_all' | {
        _all?: true;
        id?: true;
        provider?: true;
        apiKey?: true;
        model?: true;
        endpoint?: true;
        isActive?: true;
        createdAt?: true;
        updatedAt?: true;
    } | LlmConfigScalarFieldEnum | ('_all' | LlmConfigScalarFieldEnum)[];
    _sum?: {};
    _avg?: {};
    _min?: {
        id?: true;
        provider?: true;
        apiKey?: true;
        model?: true;
        endpoint?: true;
        isActive?: true;
        createdAt?: true;
        updatedAt?: true;
    } | LlmConfigScalarFieldEnum | LlmConfigScalarFieldEnum[];
    _max?: {
        id?: true;
        provider?: true;
        apiKey?: true;
        model?: true;
        endpoint?: true;
        isActive?: true;
        createdAt?: true;
        updatedAt?: true;
    } | LlmConfigScalarFieldEnum | LlmConfigScalarFieldEnum[];
};
export type LlmConfigAggregateHavingInput = {
    AND?: LlmConfigAggregateHavingInput | LlmConfigAggregateHavingInput[];
    OR?: LlmConfigAggregateHavingInput[];
    NOT?: LlmConfigAggregateHavingInput | LlmConfigAggregateHavingInput[];
    id?: string | An5.StringFilter;
    provider?: string | An5.StringFilter;
    apiKey?: string | An5.StringFilter;
    model?: string | An5.StringNullableFilter | null;
    endpoint?: string | An5.StringNullableFilter | null;
    isActive?: boolean | An5.BooleanFilter;
    createdAt?: Date | string | An5.DateTimeFilter;
    updatedAt?: Date | string | An5.DateTimeFilter;
    _count?: {
        _all?: An5.NumberFilter | number;
        id?: An5.NumberFilter | number;
        provider?: An5.NumberFilter | number;
        apiKey?: An5.NumberFilter | number;
        model?: An5.NumberFilter | number;
        endpoint?: An5.NumberFilter | number;
        isActive?: An5.NumberFilter | number;
        createdAt?: An5.NumberFilter | number;
        updatedAt?: An5.NumberFilter | number;
    };
    _sum?: {};
    _avg?: {};
    _min?: {
        id?: any;
        provider?: any;
        apiKey?: any;
        model?: any;
        endpoint?: any;
        isActive?: any;
        createdAt?: any;
        updatedAt?: any;
    };
    _max?: {
        id?: any;
        provider?: any;
        apiKey?: any;
        model?: any;
        endpoint?: any;
        isActive?: any;
        createdAt?: any;
        updatedAt?: any;
    };
};
export type LlmConfigGroupByArgs = {
    by: LlmConfigScalarFieldEnum | LlmConfigScalarFieldEnum[];
    where?: LlmConfigWhereInput;
    having?: LlmConfigAggregateHavingInput;
    orderBy?: LlmConfigOrderByWithAggregationInput | LlmConfigOrderByWithAggregationInput[];
    skip?: number;
    take?: number;
    _count?: true | '_all' | {
        _all?: true;
        id?: true;
        provider?: true;
        apiKey?: true;
        model?: true;
        endpoint?: true;
        isActive?: true;
        createdAt?: true;
        updatedAt?: true;
    } | LlmConfigScalarFieldEnum | ('_all' | LlmConfigScalarFieldEnum)[];
    _sum?: {};
    _avg?: {};
    _min?: {
        id?: true;
        provider?: true;
        apiKey?: true;
        model?: true;
        endpoint?: true;
        isActive?: true;
        createdAt?: true;
        updatedAt?: true;
    } | LlmConfigScalarFieldEnum | LlmConfigScalarFieldEnum[];
    _max?: {
        id?: true;
        provider?: true;
        apiKey?: true;
        model?: true;
        endpoint?: true;
        isActive?: true;
        createdAt?: true;
        updatedAt?: true;
    } | LlmConfigScalarFieldEnum | LlmConfigScalarFieldEnum[];
};
export type LlmConfigTableClient = TableClient<LlmConfig, LlmConfigWhereInput, LlmConfigSelect, LlmConfigInclude, LlmConfigCreateInput, LlmConfigUpdateInput, LlmConfigFindManyArgs, LlmConfigFindFirstArgs, LlmConfigFindUniqueArgs, LlmConfigCreateArgs, LlmConfigUpdateArgs, LlmConfigUpsertArgs, LlmConfigDeleteArgs, LlmConfigAggregateArgs, LlmConfigGroupByArgs, LlmConfigCreateManyArgs, LlmConfigCreateManyAndReturnArgs, LlmConfigUpdateManyArgs, LlmConfigUpdateManyAndReturnArgs>;
