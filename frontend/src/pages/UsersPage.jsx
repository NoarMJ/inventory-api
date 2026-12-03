import { Typography } from '@mui/material'

export default function UsersPage() {
  return (
    <>
      <Typography variant="h4" gutterBottom>
        User Management
      </Typography>

      <Typography color="text.secondary">
        Manage staff accounts, roles and permissions.
        Authentication will be connected in Phase 6.
      </Typography>
    </>
  )
}