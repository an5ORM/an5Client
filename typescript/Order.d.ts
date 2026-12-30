import { An5, TableClient } from './base';
export interface Order {
    id: string;
    userId: string;
    total: number;
    createdAt: Date;
}
export type OrderWhereInput = {
    AND?: OrderWhereInput | OrderWhereInput[];
    OR?: OrderWhereInput[];
    NOT?: OrderWhereInput | OrderWhereInput[];
    id?: string | An5.StringFilter;
    userId?: string | An5.StringFilter;
    total?: number | An5.NumberFilter;
    createdAt?: Date | string | An5.DateTimeFilter;
};
export type OrderSelect = {
    id?: boolean;
    userId?: boolean;
    total?: boolean;
    createdAt?: boolean;
};
export type OrderInclude = {};
export type OrderCreateInput = {
    id?: string;
    userId: string;
    total?: number;
    createdAt?: Date | string;
};
export type OrderUpdateInput = {
    userId?: string;
    total?: number | An5.IntFieldUpdateOperationsInput;
    createdAt?: Date | string;
};
export type OrderScalarFieldEnum = 'id' | 'userId' | 'total' | 'createdAt';
export type OrderOmit = {
    id?: boolean;
    userId?: boolean;
    total?: boolean;
    createdAt?: boolean;
};
export type OrderOrderByInput = {
    id?: An5.SortOrder;
    userId?: An5.SortOrder;
    total?: An5.SortOrder;
    createdAt?: An5.SortOrder;
};
export type OrderOrderByWithAggregationInput = OrderOrderByInput & {
    _count?: An5.SortOrder | An5.SortOrderInput | {
        _all?: An5.SortOrder | An5.SortOrderInput;
        id?: An5.SortOrder | An5.SortOrderInput;
        userId?: An5.SortOrder | An5.SortOrderInput;
        total?: An5.SortOrder | An5.SortOrderInput;
        createdAt?: An5.SortOrder | An5.SortOrderInput;
    };
    _sum?: {
        total?: An5.SortOrder | An5.SortOrderInput;
    };
    _avg?: {
        total?: An5.SortOrder | An5.SortOrderInput;
    };
    _min?: {
        id?: An5.SortOrder | An5.SortOrderInput;
        userId?: An5.SortOrder | An5.SortOrderInput;
        total?: An5.SortOrder | An5.SortOrderInput;
        createdAt?: An5.SortOrder | An5.SortOrderInput;
    };
    _max?: {
        id?: An5.SortOrder | An5.SortOrderInput;
        userId?: An5.SortOrder | An5.SortOrderInput;
        total?: An5.SortOrder | An5.SortOrderInput;
        createdAt?: An5.SortOrder | An5.SortOrderInput;
    };
};
export type OrderFindManyArgs = {
    where?: OrderWhereInput;
    orderBy?: OrderOrderByInput | OrderOrderByInput[];
    cursor?: OrderWhereInput;
    take?: number;
    skip?: number;
    distinct?: OrderScalarFieldEnum | OrderScalarFieldEnum[];
    include?: OrderInclude;
    select?: OrderSelect;
    omit?: OrderOmit;
};
export type OrderFindFirstArgs = {
    where?: OrderWhereInput;
    orderBy?: OrderOrderByInput | OrderOrderByInput[];
    cursor?: OrderWhereInput;
    skip?: number;
    distinct?: OrderScalarFieldEnum | OrderScalarFieldEnum[];
    include?: OrderInclude;
    select?: OrderSelect;
    omit?: OrderOmit;
};
export type OrderFindUniqueArgs = {
    where?: OrderWhereInput;
    include?: OrderInclude;
    select?: OrderSelect;
    omit?: OrderOmit;
};
export type OrderCreateArgs = {
    data: OrderCreateInput;
    include?: OrderInclude;
    select?: OrderSelect;
    omit?: OrderOmit;
};
export type OrderCreateManyArgs = {
    data: OrderCreateInput[];
    skipDuplicates?: boolean;
};
export type OrderCreateManyAndReturnArgs = {
    data: OrderCreateInput[];
    skipDuplicates?: boolean;
    include?: OrderInclude;
    select?: OrderSelect;
    omit?: OrderOmit;
};
export type OrderUpdateArgs = {
    where: OrderWhereInput;
    data: OrderUpdateInput;
    include?: OrderInclude;
    select?: OrderSelect;
    omit?: OrderOmit;
};
export type OrderUpdateManyArgs = {
    where?: OrderWhereInput;
    data: OrderUpdateInput;
};
export type OrderUpdateManyAndReturnArgs = {
    where?: OrderWhereInput;
    data: OrderUpdateInput;
    include?: OrderInclude;
    select?: OrderSelect;
    omit?: OrderOmit;
};
export type OrderUpsertArgs = {
    where: OrderWhereInput;
    create: OrderCreateInput;
    update: OrderUpdateInput;
    include?: OrderInclude;
    select?: OrderSelect;
    omit?: OrderOmit;
};
export type OrderDeleteArgs = {
    where: OrderWhereInput;
    include?: OrderInclude;
    select?: OrderSelect;
    omit?: OrderOmit;
};
export type OrderAggregateArgs = {
    where?: OrderWhereInput;
    _count?: true | '_all' | {
        _all?: true;
        id?: true;
        userId?: true;
        total?: true;
        createdAt?: true;
    } | OrderScalarFieldEnum | ('_all' | OrderScalarFieldEnum)[];
    _sum?: {
        total?: true;
    } | 'total' | ('total')[];
    _avg?: {
        total?: true;
    } | 'total' | ('total')[];
    _min?: {
        id?: true;
        userId?: true;
        total?: true;
        createdAt?: true;
    } | OrderScalarFieldEnum | OrderScalarFieldEnum[];
    _max?: {
        id?: true;
        userId?: true;
        total?: true;
        createdAt?: true;
    } | OrderScalarFieldEnum | OrderScalarFieldEnum[];
};
export type OrderAggregateHavingInput = {
    AND?: OrderAggregateHavingInput | OrderAggregateHavingInput[];
    OR?: OrderAggregateHavingInput[];
    NOT?: OrderAggregateHavingInput | OrderAggregateHavingInput[];
    id?: string | An5.StringFilter;
    userId?: string | An5.StringFilter;
    total?: number | An5.NumberFilter;
    createdAt?: Date | string | An5.DateTimeFilter;
    _count?: {
        _all?: An5.NumberFilter | number;
        id?: An5.NumberFilter | number;
        userId?: An5.NumberFilter | number;
        total?: An5.NumberFilter | number;
        createdAt?: An5.NumberFilter | number;
    };
    _sum?: {
        total?: An5.NumberFilter | number;
    };
    _avg?: {
        total?: An5.NumberFilter | number;
    };
    _min?: {
        id?: any;
        userId?: any;
        total?: any;
        createdAt?: any;
    };
    _max?: {
        id?: any;
        userId?: any;
        total?: any;
        createdAt?: any;
    };
};
export type OrderGroupByArgs = {
    by: OrderScalarFieldEnum | OrderScalarFieldEnum[];
    where?: OrderWhereInput;
    having?: OrderAggregateHavingInput;
    orderBy?: OrderOrderByWithAggregationInput | OrderOrderByWithAggregationInput[];
    skip?: number;
    take?: number;
    _count?: true | '_all' | {
        _all?: true;
        id?: true;
        userId?: true;
        total?: true;
        createdAt?: true;
    } | OrderScalarFieldEnum | ('_all' | OrderScalarFieldEnum)[];
    _sum?: {
        total?: true;
    } | 'total' | ('total')[];
    _avg?: {
        total?: true;
    } | 'total' | ('total')[];
    _min?: {
        id?: true;
        userId?: true;
        total?: true;
        createdAt?: true;
    } | OrderScalarFieldEnum | OrderScalarFieldEnum[];
    _max?: {
        id?: true;
        userId?: true;
        total?: true;
        createdAt?: true;
    } | OrderScalarFieldEnum | OrderScalarFieldEnum[];
};
export type OrderTableClient = TableClient<Order, OrderWhereInput, OrderSelect, OrderInclude, OrderCreateInput, OrderUpdateInput, OrderFindManyArgs, OrderFindFirstArgs, OrderFindUniqueArgs, OrderCreateArgs, OrderUpdateArgs, OrderUpsertArgs, OrderDeleteArgs, OrderAggregateArgs, OrderGroupByArgs, OrderCreateManyArgs, OrderCreateManyAndReturnArgs, OrderUpdateManyArgs, OrderUpdateManyAndReturnArgs>;
