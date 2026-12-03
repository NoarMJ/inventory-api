import { useState } from 'react'
import {
  Alert,
  Box,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  TextField,
} from '@mui/material'

import { useCreateProductMutation, useUpdateProductMutation } from '../services/productsApi'

const NAME_MAX_LENGTH = 150 // matches VARCHAR(150) in the database

// Converts minor units back to text for the price field: 150050 -> "1500.50"
function toPriceText(priceMinor) {
  return `${Math.floor(priceMinor / 100)}.${String(priceMinor % 100).padStart(2, '0')}`
}

// Converts "1500" or "1500.5" or "1500.50" to minor units (150050).
// Works on the text directly to avoid floating-point rounding errors.
// Returns null if the text is not a valid price.
function toMinorUnits(text) {
  const match = text.trim().match(/^(\d+)(?:\.(\d{1,2}))?$/)
  if (!match) return null

  const whole = Number(match[1])
  const cents = Number((match[2] || '').padEnd(2, '0'))
  return whole * 100 + cents
}

function validate(form) {
  const errors = {}
  const name = form.name.trim()

  if (!name) errors.name = 'Name is required'
  else if (name.length > NAME_MAX_LENGTH) errors.name = `Name must be at most ${NAME_MAX_LENGTH} characters`

  const priceMinor = toMinorUnits(form.price)
  if (priceMinor === null) errors.price = 'Enter a price like 1500 or 1500.50'
  else if (priceMinor <= 0) errors.price = 'Price must be greater than 0'

  return errors
}

// `product` is null when adding, or the product being edited.
// The page only renders this dialog while it is open, so the form
// starts fresh every time it opens.
export default function ProductFormDialog({ product, onClose }) {
  const isEdit = product !== null

  const [form, setForm] = useState(() =>
    isEdit
      ? { name: product.name, description: product.description, price: toPriceText(product.priceMinor) }
      : { name: '', description: '', price: '' },
  )
  const [errors, setErrors] = useState({})

  const [createProduct, createState] = useCreateProductMutation()
  const [updateProduct, updateState] = useUpdateProductMutation()
  const { isLoading, error } = isEdit ? updateState : createState

  const handleChange = (event) => {
    const { name, value } = event.target
    setForm((current) => ({ ...current, [name]: value }))
    setErrors((current) => ({ ...current, [name]: undefined }))
  }

  const handleClose = () => {
    if (!isLoading) onClose()
  }

  const handleSubmit = async (event) => {
    event.preventDefault()

    const formErrors = validate(form)
    if (Object.keys(formErrors).length > 0) {
      setErrors(formErrors)
      return
    }

    const values = {
      name: form.name.trim(),
      description: form.description.trim(),
      priceMinor: toMinorUnits(form.price),
    }

    try {
      // unwrap() makes a failed request throw, so we stay in the dialog
      if (isEdit) {
        await updateProduct({ id: product.id, ...values }).unwrap()
      } else {
        await createProduct(values).unwrap()
      }
      onClose()
    } catch {
      // The error is shown from the `error` value above.
    }
  }

  // The API returns errors as plain text, so error.data is a string.
  const serverMessage = error && (typeof error.data === 'string' ? error.data : 'Could not save product.')

  return (
    <Dialog open onClose={handleClose} fullWidth maxWidth="sm">
      <form onSubmit={handleSubmit} noValidate>
        <DialogTitle>{isEdit ? 'Edit product' : 'Add product'}</DialogTitle>

        <DialogContent>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2, pt: 1 }}>
            {serverMessage && <Alert severity="error">{serverMessage}</Alert>}

            <TextField
              label="Name"
              name="name"
              value={form.name}
              onChange={handleChange}
              error={Boolean(errors.name)}
              helperText={errors.name}
              required
              autoFocus
              slotProps={{ htmlInput: { maxLength: NAME_MAX_LENGTH } }}
            />

            <TextField
              label="Description"
              name="description"
              value={form.description}
              onChange={handleChange}
              multiline
              minRows={2}
            />

            <TextField
              label="Price"
              name="price"
              value={form.price}
              onChange={handleChange}
              error={Boolean(errors.price)}
              helperText={
                errors.price ||
                (isEdit
                  ? 'Stock is changed from the Stock page.'
                  : 'Stock starts at 0. Add stock from the Stock page.')
              }
              required
              slotProps={{ htmlInput: { inputMode: 'decimal' } }}
            />

            
          </Box>
        </DialogContent>

        <DialogActions sx={{ px: 3, pb: 2 }}>
          <Button onClick={handleClose} disabled={isLoading}>
            Cancel
          </Button>
          <Button type="submit" variant="contained" disabled={isLoading}>
            {isLoading ? 'Saving…' : isEdit ? 'Save changes' : 'Add product'}
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  )
}
