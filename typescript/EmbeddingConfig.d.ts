import { An5, TableClient } from './base';
export interface EmbeddingConfig {
    id: string;
    provider: string;
    apiKey: string;
    model: string | null;
    endpoint: string | null;
    isActive: boolean;
    createdAt: Date;
    updatedAt: Date;
}
export type EmbeddingConfigWhereInput = {
    AND?: EmbeddingConfigWhereInput | EmbeddingConfigWhereInput[];
    OR?: EmbeddingConfigWhereInput[];
    NOT?: EmbeddingConfigWhereInput | EmbeddingConfigWhereInput[];
    id?: string | An5.StringFilter;
    provider?: string | An5.StringFilter;
    apiKey?: string | An5.StringFilter;
    model?: string | An5.StringNullableFilter | null;
    endpoint?: string | An5.StringNullableFilter | null;
    isActive?: boolean | An5.BooleanFilter;
    createdAt?: Date | string | An5.DateTimeFilter;
    updatedAt?: Date | string | An5.DateTimeFilter;
};
export type EmbeddingConfigSelect = {
    id?: boolean;
    provider?: boolean;
    apiKey?: boolean;
    model?: boolean;
    endpoint?: boolean;
    isActive?: boolean;
    createdAt?: boolean;
    updatedAt?: boolean;
};
export type EmbeddingConfigInclude = {};
export type EmbeddingConfigCreateInput = {
    id?: string;
    provider: string;
    apiKey: string;
    model?: string | null;
    endpoint?: string | null;
    isActive?: boolean;
    createdAt?: Date | string;
    updatedAt?: Date | string;
};
export type EmbeddingConfigUpdateInput = {
    provider?: string;
    apiKey?: string;
    model?: string | null;
    endpoint?: string | null;
    isActive?: boolean;
    createdAt?: Date | string;
    updatedAt?: Date | string;
};
export type EmbeddingConfigScalarFieldEnum = 'id' | 'provider' | 'apiKey' | 'model' | 'endpoint' | 'isActive' | 'createdAt' | 'updatedAt';
export type EmbeddingConfigOmit = {
    id?: boolean;
    provider?: boolean;
    apiKey?: boolean;
    model?: boolean;
    endpoint?: boolean;
    isActive?: boolean;
    createdAt?: boolean;
    updatedAt?: boolean;
};
export type EmbeddingConfigOrderByInput = {
    id?: An5.SortOrder;
    provider?: An5.SortOrder;
    apiKey?: An5.SortOrder;
    model?: An5.SortOrder | An5.SortOrderInput;
    endpoint?: An5.SortOrder | An5.SortOrderInput;
    isActive?: An5.SortOrder;
    createdAt?: An5.SortOrder;
    updatedAt?: An5.SortOrder;
};
export type EmbeddingConfigOrderByWithAggregationInput = EmbeddingConfigOrderByInput & {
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
export type EmbeddingConfigFindManyArgs = {
    where?: EmbeddingConfigWhereInput;
    orderBy?: EmbeddingConfigOrderByInput | EmbeddingConfigOrderByInput[];
    cursor?: EmbeddingConfigWhereInput;
    take?: number;
    skip?: number;
    distinct?: EmbeddingConfigScalarFieldEnum | EmbeddingConfigScalarFieldEnum[];
    include?: EmbeddingConfigInclude;
    select?: EmbeddingConfigSelect;
    omit?: EmbeddingConfigOmit;
};
export type EmbeddingConfigFindFirstArgs = {
    where?: EmbeddingConfigWhereInput;
    orderBy?: EmbeddingConfigOrderByInput | EmbeddingConfigOrderByInput[];
    cursor?: EmbeddingConfigWhereInput;
    skip?: number;
    distinct?: EmbeddingConfigScalarFieldEnum | EmbeddingConfigScalarFieldEnum[];
    include?: EmbeddingConfigInclude;
    select?: EmbeddingConfigSelect;
    omit?: EmbeddingConfigOmit;
};
export type EmbeddingConfigFindUniqueArgs = {
    where?: EmbeddingConfigWhereInput;
    include?: EmbeddingConfigInclude;
    select?: EmbeddingConfigSelect;
    omit?: EmbeddingConfigOmit;
};
export type EmbeddingConfigCreateArgs = {
    data: EmbeddingConfigCreateInput;
    include?: EmbeddingConfigInclude;
    select?: EmbeddingConfigSelect;
    omit?: EmbeddingConfigOmit;
};
export type EmbeddingConfigCreateManyArgs = {
    data: EmbeddingConfigCreateInput[];
    skipDuplicates?: boolean;
};
export type EmbeddingConfigCreateManyAndReturnArgs = {
    data: EmbeddingConfigCreateInput[];
    skipDuplicates?: boolean;
    include?: EmbeddingConfigInclude;
    select?: EmbeddingConfigSelect;
    omit?: EmbeddingConfigOmit;
};
export type EmbeddingConfigUpdateArgs = {
    where: EmbeddingConfigWhereInput;
    data: EmbeddingConfigUpdateInput;
    include?: EmbeddingConfigInclude;
    select?: EmbeddingConfigSelect;
    omit?: EmbeddingConfigOmit;
};
export type EmbeddingConfigUpdateManyArgs = {
    where?: EmbeddingConfigWhereInput;
    data: EmbeddingConfigUpdateInput;
};
export type EmbeddingConfigUpdateManyAndReturnArgs = {
    where?: EmbeddingConfigWhereInput;
    data: EmbeddingConfigUpdateInput;
    include?: EmbeddingConfigInclude;
    select?: EmbeddingConfigSelect;
    omit?: EmbeddingConfigOmit;
};
export type EmbeddingConfigUpsertArgs = {
    where: EmbeddingConfigWhereInput;
    create: EmbeddingConfigCreateInput;
    update: EmbeddingConfigUpdateInput;
    include?: EmbeddingConfigInclude;
    select?: EmbeddingConfigSelect;
    omit?: EmbeddingConfigOmit;
};
export type EmbeddingConfigDeleteArgs = {
    where: EmbeddingConfigWhereInput;
    include?: EmbeddingConfigInclude;
    select?: EmbeddingConfigSelect;
    omit?: EmbeddingConfigOmit;
};
export type EmbeddingConfigAggregateArgs = {
    where?: EmbeddingConfigWhereInput;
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
    } | EmbeddingConfigScalarFieldEnum | ('_all' | EmbeddingConfigScalarFieldEnum)[];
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
    } | EmbeddingConfigScalarFieldEnum | EmbeddingConfigScalarFieldEnum[];
    _max?: {
        id?: true;
        provider?: true;
        apiKey?: true;
        model?: true;
        endpoint?: true;
        isActive?: true;
        createdAt?: true;
        updatedAt?: true;
    } | EmbeddingConfigScalarFieldEnum | EmbeddingConfigScalarFieldEnum[];
};
export type EmbeddingConfigAggregateHavingInput = {
    AND?: EmbeddingConfigAggregateHavingInput | EmbeddingConfigAggregateHavingInput[];
    OR?: EmbeddingConfigAggregateHavingInput[];
    NOT?: EmbeddingConfigAggregateHavingInput | EmbeddingConfigAggregateHavingInput[];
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
export type EmbeddingConfigGroupByArgs = {
    by: EmbeddingConfigScalarFieldEnum | EmbeddingConfigScalarFieldEnum[];
    where?: EmbeddingConfigWhereInput;
    having?: EmbeddingConfigAggregateHavingInput;
    orderBy?: EmbeddingConfigOrderByWithAggregationInput | EmbeddingConfigOrderByWithAggregationInput[];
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
    } | EmbeddingConfigScalarFieldEnum | ('_all' | EmbeddingConfigScalarFieldEnum)[];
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
    } | EmbeddingConfigScalarFieldEnum | EmbeddingConfigScalarFieldEnum[];
    _max?: {
        id?: true;
        provider?: true;
        apiKey?: true;
        model?: true;
        endpoint?: true;
        isActive?: true;
        createdAt?: true;
        updatedAt?: true;
    } | EmbeddingConfigScalarFieldEnum | EmbeddingConfigScalarFieldEnum[];
};
export type EmbeddingConfigTableClient = TableClient<EmbeddingConfig, EmbeddingConfigWhereInput, EmbeddingConfigSelect, EmbeddingConfigInclude, EmbeddingConfigCreateInput, EmbeddingConfigUpdateInput, EmbeddingConfigFindManyArgs, EmbeddingConfigFindFirstArgs, EmbeddingConfigFindUniqueArgs, EmbeddingConfigCreateArgs, EmbeddingConfigUpdateArgs, EmbeddingConfigUpsertArgs, EmbeddingConfigDeleteArgs, EmbeddingConfigAggregateArgs, EmbeddingConfigGroupByArgs, EmbeddingConfigCreateManyArgs, EmbeddingConfigCreateManyAndReturnArgs, EmbeddingConfigUpdateManyArgs, EmbeddingConfigUpdateManyAndReturnArgs>;
