import { baseApi } from './baseApi'

// type is 'in', 'out' or 'adjust' and matches the backend routes:
//   POST /products/{id}/stock/in      { quantity, reason, reference }
//   POST /products/{id}/stock/out     { quantity, reason, reference }
//   POST /products/{id}/stock/adjust  { quantityChange, reason, reference }
export const stockApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    recordStockMovement: builder.mutation({
      query: ({ productId, type, quantity, reason, reference }) => ({
        url: `/products/${productId}/stock/${type}`,
        method: 'POST',
        body:
          type === 'adjust'
            ? { quantityChange: quantity, reason, reference }
            : { quantity, reason, reference },
      }),
      // The product's quantity changes, so refresh the product list too.
      invalidatesTags: ['Product', 'Stock'],
    }),
  }),
})

export const { useRecordStockMovementMutation } = stockApi
