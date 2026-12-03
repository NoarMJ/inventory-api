import { Box, Button, Typography } from '@mui/material'
import { Link } from 'react-router-dom'

export default function NotFoundPage() {
  return (
    <Box>
      <Typography variant="h4" gutterBottom>
        Page not found
      </Typography>

      <Typography color="text.secondary" mb={3}>
        The page you are looking for does not exist.
      </Typography>

      <Button component={Link} to="/dashboard" variant="contained">
        Back to dashboard
      </Button>
    </Box>
  )
}