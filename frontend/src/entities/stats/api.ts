import { keepPreviousData, queryOptions } from '@tanstack/react-query'
import { api, unwrap, type Schemas } from '@/shared/api/client'

export type DescribeRequest = Schemas['DescribeRequest']
export type DescribeResponse = Schemas['DescribeResponse']
export type ProportionsRequest = Schemas['ProportionsRequest']
export type ProportionsResponse = Schemas['ProportionsResponse']
export type CompareProportionsRequest = Schemas['CompareProportionsRequest']
export type ProportionComparison = Schemas['ProportionComparison']
export type CorrelationRequest = Schemas['CorrelationRequest']
export type CorrelationResponse = Schemas['CorrelationResponse']
export type ForecastRequest = Schemas['ForecastRequest']
export type Forecast = Schemas['Forecast']
export type FunnelUnit = Schemas['FunnelUnit']
export type Count = Schemas['Count']
export type TestResult = Schemas['TestResult']
export type Funnel = Schemas['Funnel']
export type LinearFit = Schemas['LinearFit']
export type CorrelationMatrixRequest = Schemas['CorrelationMatrixRequest']
export type CorrelationMatrix = Schemas['CorrelationMatrix']
export type ContributionsRequest = Schemas['ContributionsRequest']
export type ContributionResult = Schemas['ContributionResult']

/**
 * Các phép tính thống kê là hàm thuần của dữ liệu gửi lên, nên dùng truy vấn (không phải mutation)
 * với khóa cache chứa chính dữ liệu: cùng dữ liệu thì không gọi lại API.
 */
const common = { staleTime: Infinity, placeholderData: keepPreviousData, retry: false } as const

export const statsQueries = {
  describe: (body: DescribeRequest) =>
    queryOptions({
      queryKey: ['stats', 'describe', body],
      queryFn: async () => unwrap(await api.POST('/api/v1/stats/describe', { body })),
      ...common,
    }),
  proportions: (body: ProportionsRequest) =>
    queryOptions({
      queryKey: ['stats', 'proportions', body],
      queryFn: async () => unwrap(await api.POST('/api/v1/stats/proportions', { body })),
      ...common,
    }),
  compareProportions: (body: CompareProportionsRequest) =>
    queryOptions({
      queryKey: ['stats', 'compare-proportions', body],
      queryFn: async () => unwrap(await api.POST('/api/v1/stats/compare-proportions', { body })),
      ...common,
    }),
  correlation: (body: CorrelationRequest) =>
    queryOptions({
      queryKey: ['stats', 'correlation', body],
      queryFn: async () => unwrap(await api.POST('/api/v1/stats/correlation', { body })),
      ...common,
    }),
  correlationMatrix: (body: CorrelationMatrixRequest) =>
    queryOptions({
      queryKey: ['stats', 'correlation-matrix', body],
      queryFn: async () => unwrap(await api.POST('/api/v1/stats/correlation-matrix', { body })),
      ...common,
    }),
  contributions: (body: ContributionsRequest) =>
    queryOptions({
      queryKey: ['stats', 'contributions', body],
      queryFn: async () => unwrap(await api.POST('/api/v1/stats/contributions', { body })),
      ...common,
    }),
  forecast: (body: ForecastRequest) =>
    queryOptions({
      queryKey: ['stats', 'forecast', body],
      queryFn: async () => unwrap(await api.POST('/api/v1/stats/forecast', { body })),
      ...common,
    }),
}
