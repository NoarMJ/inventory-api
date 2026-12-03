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
  ToggleButton,
  ToggleButtonGroup,
  Typography,
} from '@mui/material'

import { useRecordStockMovementMutation } from '../services/stockApi'

const REFERENCE_MAX_LENGTH = 100 // matches VARCHAR(100) in the database
const MAX_QUANTITY = 2147483647 // Postgres INTEGER limit

const TYPES = {
  in: { label: 'Stock in', quantityLabel: 'Quantity to add', reasonHint: 'e.g. Supplier delivery' },
  out: { label: 'Stock out', quantityLabel: 'Quantity to remove', reasonHint: 'e.g. Sold, Returned to supplier' },
  adjust: { label: 'Adjust', quantityLabel: 'Change (+ or −)', reasonHint: 'e.g. Stock count correction, Damaged' },
}

// Returns the signed change this form would make, or null if the quantity is invalid.
function getChange(type, quantityText) {
  const text = quantityText.trim()
  const pattern = type === 'adjust' ? /^[+-]?\d+$/ : /^\d+$/
  if (!pattern.test(text)) return null

  const value = Number(text)
  if (value === 0 || Math.abs(value) > MAX_QUANTITY) return null

  return type === 'out' ? -value : value
}

export default function StockDialog({ product, onClose }) {
  const [type, setType] = useState('in')
  const [form, setForm] = useState({ quantity: '', reason: '', reference: '' })
  const [errors, setErrors] = useState({})
  const [recordMovement, { isLoading, error, reset }] = useRecordStockMovementMutation()

  const change = getChange(type, form.quantity)
  const newQuantity = change === null ? null : product.quantity + change

  const handleTypeChange = (_event, value) => {
    if (value) {
      setType(value)
      setErrors({})
      reset()
    }
  }

  const handleChange = (event) => {
    const { name, value } = event.target
    setForm((current) => ({ ...current, [name]: value }))
    setErrors((current) => ({ ...current, [name]: undefined }))
  }

  const validate = () => {
    const formErrors = {}

    if (change === null) {
      formErrors.quantity =
        type === 'adjust' ? 'Enter a whole number other than 0, e.g. 5 or -3' : 'Enter a whole number greater than 0'
    } else if (newQuantity < 0) {
      formErrors.quantity = `Only ${product.quantity} in stock`
    }

    if (!form.reason.trim()) formErrors.reason = 'Reason is required'
    if (form.reference.trim().length > REFERENCE_MAX_LENGTH) {
      formErrors.reference = `At most ${REFERENCE_MAX_LENGTH} characters`
    }

    return formErrors
  }

  const handleSubmit = async (event) => {
    event.preventDefault()

    const formErrors = validate()
    if (Object.keys(formErrors).length > 0) {
      setErrors(formErrors)
      return
    }

    try {
      await recordMovement({
        productId: product.id,
        type,
        // in/out send a positive amount; adjust sends the signed change
        quantity: type === 'adjust' ? change : Math.abs(change),
        reason: form.reason.trim(),
        reference: form.reference.trim() || null,
      }).unwrap()
      onClose()
    } catch {
      // The error is shown below.
    }
  }

  // e.g. 409 "Not enough stock for this change"
  const serverMessage = error && (typeof error.data === 'string' ? error.data : 'Could not update stock.')

  return (
    <Dialog open onClose={isLoading ? undefined : onClose} fullWidth maxWidth="sm">
      <form onSubmit={handleSubmit} noValidate>
        <DialogTitle>Update stock: {product.name}</DialogTitle>

        <DialogContent>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2, pt: 1 }}>
            {serverMessage && <Alert severity="error">{serverMessage}</Alert>}

            <ToggleButtonGroup value={type} exclusive onChange={handleTypeChange} fullWidth size="small">
              {Object.entries(TYPES).map(([value, { label }]) => (
                <ToggleButton key={value} value={value}>
                  {label}
                </ToggleButton>
              ))}
            </ToggleButtonGroup>

            <TextField
              label={TYPES[type].quantityLabel}
              name="quantity"
              value={form.quantity}
              onChange={handleChange}
              error={Boolean(errors.quantity)}
              helperText={errors.quantity}
              required
              autoFocus
              slotProps={{ htmlInput: { inputMode: type === 'adjust' ? 'text' : 'numeric' } }}
            />

            <TextField
              label="Reason"
              name="reason"
              value={form.reason}
              onChange={handleChange}
              error={Boolean(errors.reason)}
              helperText={errors.reason || TYPES[type].reasonHint}
              required
            />

            <TextField
              label="Reference (optional)"
              name="reference"
              value={form.reference}
              onChange={handleChange}
              error={Boolean(errors.reference)}
              helperText={errors.reference || 'e.g. invoice or order number'}
              slotProps={{ htmlInput: { maxLength: REFERENCE_MAX_LENGTH } }}
            />

            <Typography color={newQuantity !== null && newQuantity < 0 ? 'error' : 'text.secondary'}>
              Current stock: <strong>{product.quantity}</strong>
              {newQuantity !== null && (
                <>
                  {' '}→ new stock: <strong>{newQuantity}</strong>
                </>
              )}
            </Typography>
          </Box>
        </DialogContent>

        <DialogActions sx={{ px: 3, pb: 2 }}>
          <Button onClick={onClose} disabled={isLoading}>
            Cancel
          </Button>
          <Button type="submit" variant="contained" disabled={isLoading}>
            {isLoading ? 'Saving…' : 'Save'}
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  )
}
