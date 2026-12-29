import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client.ts'
import type { OrderInput, ProductInput, ProductQuery, StockInput } from '../api/types.ts'

export function useProducts(query: ProductQuery) {
  return useQuery({
    queryKey: ['products', query],
    queryFn: ({ signal }) => api.listProducts(query, signal),
    placeholderData: keepPreviousData,
  })
}

export function useMovements(productId: number) {
  return useQuery({
    queryKey: ['movements', productId],
    queryFn: ({ signal }) => api.listMovements(productId, signal),
  })
}

export function useSummary() {
  return useQuery({ queryKey: ['summary'], queryFn: ({ signal }) => api.getSummary(signal) })
}

export function useTodaySales() {
  return useQuery({ queryKey: ['today-sales'], queryFn: ({ signal }) => api.getTodaySales(signal) })
}

export function useOrders(page: number, limit: number) {
  return useQuery({
    queryKey: ['orders', page, limit],
    queryFn: ({ signal }) => api.listOrders(page, limit, signal),
    placeholderData: keepPreviousData,
  })
}

export function useOrder(id: number) {
  return useQuery({ queryKey: ['order', id], queryFn: ({ signal }) => api.getOrder(id, signal) })
}

/**
 * A mutation that refetches all server data when it settles. It does so on
 * failure too: a 409 means that what is on screen was out of date.
 */
function useServerMutation<Input, Output>(mutationFn: (input: Input) => Promise<Output>) {
  const queryClient = useQueryClient()
  return useMutation({ mutationFn, onSettled: () => queryClient.invalidateQueries() })
}

export const useSaveProduct = (id: number | null) =>
  useServerMutation((input: ProductInput) =>
    id === null ? api.createProduct(input) : api.updateProduct(id, input),
  )

export const useDeleteProduct = () => useServerMutation((id: number) => api.deleteProduct(id))

export const useAdjustStock = (id: number) =>
  useServerMutation((input: StockInput) => api.adjustStock(id, input))

export const useCreateOrder = () =>
  useServerMutation(({ input, key }: { input: OrderInput; key: string }) => api.createOrder(input, key))

export const useCancelOrder = (id: number) => useServerMutation(() => api.cancelOrder(id))
