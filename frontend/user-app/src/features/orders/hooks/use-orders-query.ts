import { keepPreviousData, useQuery } from '@tanstack/react-query';

import { queryKeys } from '../../../lib/query-keys';
import { listOrders } from '../api/orders.api';

export function useOrdersQuery(cursor: string, pageSize: number) {
  return useQuery({
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) => listOrders({ cursor, page_size: pageSize }, signal),
    queryKey: queryKeys.orders.list(cursor, pageSize),
    staleTime: 30 * 1000,
  });
}
