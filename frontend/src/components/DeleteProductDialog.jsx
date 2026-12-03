import {
  Alert,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogContentText,
  DialogTitle,
} from '@mui/material'

import { useDeleteProductMutation } from '../services/productsApi'

export default function DeleteProductDialog({ product, onClose }) {
  const [deleteProduct, { isLoading, error }] = useDeleteProductMutation()

  const handleDelete = async () => {
    try {
      await deleteProduct(product.id).unwrap()
      onClose()
    } catch {
      // The error is shown below.
    }
  }

  // e.g. 409 "This product has stock history and cannot be deleted"
  const serverMessage = error && (typeof error.data === 'string' ? error.data : 'Could not delete product.')

  return (
    <Dialog open onClose={isLoading ? undefined : onClose} fullWidth maxWidth="xs">
      <DialogTitle>Delete product?</DialogTitle>

      <DialogContent>
        {serverMessage && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {serverMessage}
          </Alert>
        )}

        <DialogContentText>
          <strong>{product.name}</strong> will be permanently deleted.
        </DialogContentText>
      </DialogContent>

      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose} disabled={isLoading}>
          Cancel
        </Button>
        <Button color="error" variant="contained" onClick={handleDelete} disabled={isLoading}>
          {isLoading ? 'Deleting…' : 'Delete'}
        </Button>
      </DialogActions>
    </Dialog>
  )
}
