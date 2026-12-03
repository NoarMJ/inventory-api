import { useState } from 'react'
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  IconButton,
  Paper,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Tooltip,
  Typography,
} from '@mui/material'

import {
  Add as AddIcon,
  DeleteOutlined as DeleteIcon,
  EditOutlined as EditIcon,
  SwapHorizOutlined as StockIcon,
} from '@mui/icons-material'

import DeleteProductDialog from '../components/DeleteProductDialog'
import ProductFormDialog from '../components/ProductFormDialog'
import StockDialog from '../components/StockDialog'
import { useGetProductsQuery } from '../services/productsApi'

// Prices are stored in minor units (cents), e.g. 150000 -> 1,500.00
function formatPrice(priceMinor) {
  return (priceMinor / 100).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
}

export default function ProductsPage() {
  const { data: products = [], isLoading, isError, error } = useGetProductsQuery()
  // undefined = form closed, null = adding, a product = editing that product
  const [formProduct, setFormProduct] = useState(undefined)
  // the product waiting for delete confirmation, or null
  const [productToDelete, setProductToDelete] = useState(null)
  // the product whose stock is being updated, or null
  const [stockProduct, setStockProduct] = useState(null)

  return (
    <>
      <Box
        sx={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'flex-start',
          flexWrap: 'wrap',
          gap: 2,
          mb: 3,
        }}
      >
        <Box>
          <Typography variant="h4" gutterBottom>
            Products
          </Typography>

          <Typography color="text.secondary">
            Manage your inventory products.
          </Typography>
        </Box>

        <Button variant="contained" startIcon={<AddIcon />} onClick={() => setFormProduct(null)}>
          Add product
        </Button>
      </Box>

      {formProduct !== undefined && (
        <ProductFormDialog product={formProduct} onClose={() => setFormProduct(undefined)} />
      )}

      {productToDelete && (
        <DeleteProductDialog product={productToDelete} onClose={() => setProductToDelete(null)} />
      )}

      {stockProduct && <StockDialog product={stockProduct} onClose={() => setStockProduct(null)} />}

      {isLoading && (
        <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
          <CircularProgress />
        </Box>
      )}

      {isError && (
        <Alert severity="error">
          Could not load products. {typeof error?.data === 'string' ? error.data : ''}
        </Alert>
      )}

      {!isLoading && !isError && (
        <TableContainer component={Paper}>
          <Table>
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                <TableCell>Description</TableCell>
                <TableCell align="right">Price</TableCell>
                <TableCell align="right">Quantity</TableCell>
                <TableCell align="right">Actions</TableCell>
              </TableRow>
            </TableHead>

            <TableBody>
              {products.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5} align="center" sx={{ py: 4, color: 'text.secondary' }}>
                    No products yet.
                  </TableCell>
                </TableRow>
              ) : (
                products.map((product) => (
                  <TableRow key={product.id} hover>
                    <TableCell sx={{ fontWeight: 600 }}>{product.name}</TableCell>
                    <TableCell sx={{ color: 'text.secondary' }}>
                      {product.description || '—'}
                    </TableCell>
                    <TableCell align="right">{formatPrice(product.priceMinor)}</TableCell>
                    <TableCell align="right">{product.quantity}</TableCell>
                    <TableCell align="right" sx={{ whiteSpace: 'nowrap' }}>
                      <Tooltip title="Update stock">
                        <IconButton aria-label={`Update stock for ${product.name}`} onClick={() => setStockProduct(product)}>
                          <StockIcon fontSize="small" />
                        </IconButton>
                      </Tooltip>
                      <Tooltip title="Edit">
                        <IconButton aria-label={`Edit ${product.name}`} onClick={() => setFormProduct(product)}>
                          <EditIcon fontSize="small" />
                        </IconButton>
                      </Tooltip>
                      <Tooltip title="Delete">
                        <IconButton
                          aria-label={`Delete ${product.name}`}
                          color="error"
                          onClick={() => setProductToDelete(product)}
                        >
                          <DeleteIcon fontSize="small" />
                        </IconButton>
                      </Tooltip>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </TableContainer>
      )}
    </>
  )
}
