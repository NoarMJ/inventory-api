import {
  Alert,
  Box,
  Card,
  CardContent,
  Chip,
  Grid,
  Skeleton,
  Typography,
} from '@mui/material'

import {
  Inventory2Outlined,
  CategoryOutlined,
  WarningAmberOutlined,
  SwapHorizOutlined,
} from '@mui/icons-material'

import { useGetHealthQuery } from '../services/healthApi'

const summaryCards = [
  {
    title: 'Total Products',
    value: '—',
    description: 'Product records',
    icon: <Inventory2Outlined />,
  },
  {
    title: 'Categories',
    value: '—',
    description: 'Product categories',
    icon: <CategoryOutlined />,
  },
  {
    title: 'Low Stock',
    value: '—',
    description: 'Products requiring attention',
    icon: <WarningAmberOutlined />,
  },
  {
    title: 'Stock Movements',
    value: '—',
    description: 'Recorded inventory changes',
    icon: <SwapHorizOutlined />,
  },
]

export default function DashboardPage() {
  const {
    data,
    isLoading,
    isError,
  } = useGetHealthQuery()

  return (
    <Box>
      <Box
        sx={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'flex-start',
          flexWrap: 'wrap',
          gap: 2,
          mb: 4,
        }}
      >
        <Box>
          <Typography variant="h4" gutterBottom>
            Dashboard
          </Typography>

          <Typography color="text.secondary">
            Overview of your inventory operations.
          </Typography>
        </Box>

        <Chip
          label={
            isLoading
              ? 'Checking API...'
              : isError
                ? 'API Offline'
                : 'API Connected'
          }
          color={
            isLoading
              ? 'default'
              : isError
                ? 'error'
                : 'success'
          }
          variant="outlined"
        />
      </Box>

      {isError && (
        <Alert severity="warning" sx={{ mb: 3 }}>
          The frontend cannot currently reach the Go API.
          Check that your backend is running and that the API URL
          in .env.local is correct.
        </Alert>
      )}

      {data && (
        <Alert severity="success" sx={{ mb: 3 }}>
          Backend connection successful.
          {data.message ? ` ${data.message}` : ''}
        </Alert>
      )}

      <Grid container spacing={3}>
        {summaryCards.map((card) => (
          <Grid
            key={card.title}
            size={{ xs: 12, sm: 6, lg: 3 }}
          >
            <Card
              elevation={0}
              sx={{
                border: '1px solid',
                borderColor: 'divider',
                height: '100%',
              }}
            >
              <CardContent>
                <Box
                  sx={{
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    mb: 2,
                  }}
                >
                  <Typography
                    color="text.secondary"
                    variant="body2"
                    fontWeight={600}
                  >
                    {card.title}
                  </Typography>

                  <Box sx={{ color: 'primary.main' }}>
                    {card.icon}
                  </Box>
                </Box>

                {isLoading ? (
                  <Skeleton width="45%" height={42} />
                ) : (
                  <Typography variant="h4" fontWeight={700}>
                    {card.value}
                  </Typography>
                )}

                <Typography
                  variant="caption"
                  color="text.secondary"
                >
                  {card.description}
                </Typography>
              </CardContent>
            </Card>
          </Grid>
        ))}
      </Grid>

      <Card
        elevation={0}
        sx={{
          mt: 4,
          border: '1px solid',
          borderColor: 'divider',
        }}
      >
        <CardContent sx={{ p: 3 }}>
          <Typography variant="h6" gutterBottom>
            Welcome to Inventory Management
          </Typography>

          <Typography color="text.secondary">
            Your inventory workspace is ready. Product statistics,
            stock levels, user activity and reports will appear here
            as we connect the application to the backend.
          </Typography>
        </CardContent>
      </Card>
    </Box>
  )
}