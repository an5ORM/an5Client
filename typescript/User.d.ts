import { An5, TableClient } from './base';
export interface User {
    id: string;
    email: string;
    name: string | null;
    createdAt: Date;
}
export type UserWhereInput = {
    AND?: UserWhereInput | UserWhereInput[];
    OR?: UserWhereInput[];
    NOT?: UserWhereInput | UserWhereInput[];
    id?: string | An5.StringFilter;
    email?: string | An5.StringFilter;
    name?: string | An5.StringNullableFilter | null;
    createdAt?: Date | string | An5.DateTimeFilter;
};
export type UserSelect = {
    id?: boolean;
    email?: boolean;
    name?: boolean;
    createdAt?: boolean;
};
export type UserInclude = {};
export type UserCreateInput = {
    id?: string;
    email: string;
    name?: string | null;
    createdAt?: Date | string;
};
export type UserUpdateInput = {
    email?: string;
    name?: string | null;
    createdAt?: Date | string;
};
export type UserScalarFieldEnum = 'id' | 'email' | 'name' | 'createdAt';
export type UserOmit = {
    id?: boolean;
    email?: boolean;
    name?: boolean;
    createdAt?: boolean;
};
export type UserOrderByInput = {
    id?: An5.SortOrder;
    email?: An5.SortOrder;
    name?: An5.SortOrder | An5.SortOrderInput;
    createdAt?: An5.SortOrder;
};
export type UserOrderByWithAggregationInput = UserOrderByInput & {
    _count?: An5.SortOrder | An5.SortOrderInput | {
        _all?: An5.SortOrder | An5.SortOrderInput;
        id?: An5.SortOrder | An5.SortOrderInput;
        email?: An5.SortOrder | An5.SortOrderInput;
        name?: An5.SortOrder | An5.SortOrderInput;
        createdAt?: An5.SortOrder | An5.SortOrderInput;
    };
    _sum?: {};
    _avg?: {};
    _min?: {
        id?: An5.SortOrder | An5.SortOrderInput;
        email?: An5.SortOrder | An5.SortOrderInput;
        name?: An5.SortOrder | An5.SortOrderInput;
        createdAt?: An5.SortOrder | An5.SortOrderInput;
    };
    _max?: {
        id?: An5.SortOrder | An5.SortOrderInput;
        email?: An5.SortOrder | An5.SortOrderInput;
        name?: An5.SortOrder | An5.SortOrderInput;
        createdAt?: An5.SortOrder | An5.SortOrderInput;
    };
};
export type UserFindManyArgs = {
    where?: UserWhereInput;
    orderBy?: UserOrderByInput | UserOrderByInput[];
    cursor?: UserWhereInput;
    take?: number;
    skip?: number;
    distinct?: UserScalarFieldEnum | UserScalarFieldEnum[];
    include?: UserInclude;
    select?: UserSelect;
    omit?: UserOmit;
};
export type UserFindFirstArgs = {
    where?: UserWhereInput;
    orderBy?: UserOrderByInput | UserOrderByInput[];
    cursor?: UserWhereInput;
    skip?: number;
    distinct?: UserScalarFieldEnum | UserScalarFieldEnum[];
    include?: UserInclude;
    select?: UserSelect;
    omit?: UserOmit;
};
export type UserFindUniqueArgs = {
    where?: UserWhereInput;
    include?: UserInclude;
    select?: UserSelect;
    omit?: UserOmit;
};
export type UserCreateArgs = {
    data: UserCreateInput;
    include?: UserInclude;
    select?: UserSelect;
    omit?: UserOmit;
};
export type UserCreateManyArgs = {
    data: UserCreateInput[];
    skipDuplicates?: boolean;
};
export type UserCreateManyAndReturnArgs = {
    data: UserCreateInput[];
    skipDuplicates?: boolean;
    include?: UserInclude;
    select?: UserSelect;
    omit?: UserOmit;
};
export type UserUpdateArgs = {
    where: UserWhereInput;
    data: UserUpdateInput;
    include?: UserInclude;
    select?: UserSelect;
    omit?: UserOmit;
};
export type UserUpdateManyArgs = {
    where?: UserWhereInput;
    data: UserUpdateInput;
};
export type UserUpdateManyAndReturnArgs = {
    where?: UserWhereInput;
    data: UserUpdateInput;
    include?: UserInclude;
    select?: UserSelect;
    omit?: UserOmit;
};
export type UserUpsertArgs = {
    where: UserWhereInput;
    create: UserCreateInput;
    update: UserUpdateInput;
    include?: UserInclude;
    select?: UserSelect;
    omit?: UserOmit;
};
export type UserDeleteArgs = {
    where: UserWhereInput;
    include?: UserInclude;
    select?: UserSelect;
    omit?: UserOmit;
};
export type UserAggregateArgs = {
    where?: UserWhereInput;
    _count?: true | '_all' | {
        _all?: true;
        id?: true;
        email?: true;
        name?: true;
        createdAt?: true;
    } | UserScalarFieldEnum | ('_all' | UserScalarFieldEnum)[];
    _sum?: {};
    _avg?: {};
    _min?: {
        id?: true;
        email?: true;
        name?: true;
        createdAt?: true;
    } | UserScalarFieldEnum | UserScalarFieldEnum[];
    _max?: {
        id?: true;
        email?: true;
        name?: true;
        createdAt?: true;
    } | UserScalarFieldEnum | UserScalarFieldEnum[];
};
export type UserAggregateHavingInput = {
    AND?: UserAggregateHavingInput | UserAggregateHavingInput[];
    OR?: UserAggregateHavingInput[];
    NOT?: UserAggregateHavingInput | UserAggregateHavingInput[];
    id?: string | An5.StringFilter;
    email?: string | An5.StringFilter;
    name?: string | An5.StringNullableFilter | null;
    createdAt?: Date | string | An5.DateTimeFilter;
    _count?: {
        _all?: An5.NumberFilter | number;
        id?: An5.NumberFilter | number;
        email?: An5.NumberFilter | number;
        name?: An5.NumberFilter | number;
        createdAt?: An5.NumberFilter | number;
    };
    _sum?: {};
    _avg?: {};
    _min?: {
        id?: any;
        email?: any;
        name?: any;
        createdAt?: any;
    };
    _max?: {
        id?: any;
        email?: any;
        name?: any;
        createdAt?: any;
    };
};
export type UserGroupByArgs = {
    by: UserScalarFieldEnum | UserScalarFieldEnum[];
    where?: UserWhereInput;
    having?: UserAggregateHavingInput;
    orderBy?: UserOrderByWithAggregationInput | UserOrderByWithAggregationInput[];
    skip?: number;
    take?: number;
    _count?: true | '_all' | {
        _all?: true;
        id?: true;
        email?: true;
        name?: true;
        createdAt?: true;
    } | UserScalarFieldEnum | ('_all' | UserScalarFieldEnum)[];
    _sum?: {};
    _avg?: {};
    _min?: {
        id?: true;
        email?: true;
        name?: true;
        createdAt?: true;
    } | UserScalarFieldEnum | UserScalarFieldEnum[];
    _max?: {
        id?: true;
        email?: true;
        name?: true;
        createdAt?: true;
    } | UserScalarFieldEnum | UserScalarFieldEnum[];
};
export type UserTableClient = TableClient<User, UserWhereInput, UserSelect, UserInclude, UserCreateInput, UserUpdateInput, UserFindManyArgs, UserFindFirstArgs, UserFindUniqueArgs, UserCreateArgs, UserUpdateArgs, UserUpsertArgs, UserDeleteArgs, UserAggregateArgs, UserGroupByArgs, UserCreateManyArgs, UserCreateManyAndReturnArgs, UserUpdateManyArgs, UserUpdateManyAndReturnArgs>;
