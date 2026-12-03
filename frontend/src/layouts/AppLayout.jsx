import { useState } from 'react'
import {
  AppBar,
  Avatar,
  Box,
  Divider,
  Drawer,
  IconButton,
  List,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Toolbar,
  Typography,
  useMediaQuery,
} from '@mui/material'

import {
  CategoryOutlined,
  DashboardOutlined,
  Inventory2Outlined,
  Menu as MenuIcon,
  PeopleOutlined,
  SwapHorizOutlined,
} from '@mui/icons-material'

import { useTheme } from '@mui/material/styles'
import { NavLink, Outlet, useLocation } from 'react-router-dom'

const DRAWER_WIDTH = 260

const navigationItems = [
  {
    label: 'Dashboard',
    path: '/dashboard',
    icon: <DashboardOutlined />,
  },
  {
    label: 'Products',
    path: '/products',
    icon: <Inventory2Outlined />,
  },
  {
    label: 'Categories',
    path: '/categories',
    icon: <CategoryOutlined />,
  },
  {
    label: 'Stock Management',
    path: '/stock',
    icon: <SwapHorizOutlined />,
  },
  {
    label: 'Users',
    path: '/users',
    icon: <PeopleOutlined />,
  },
]

export default function AppLayout() {
  const [mobileOpen, setMobileOpen] = useState(false)

  const theme = useTheme()
  const isDesktop = useMediaQuery(theme.breakpoints.up('md'))

  const location = useLocation()

  const currentPage =
    navigationItems.find((item) => item.path === location.pathname)

  const drawerContent = (
    <Box>
      <Box sx={{ px: 3, py: 3 }}>
        <Typography variant="h5" fontWeight={800} color="primary">
          Inventory
        </Typography>

        <Typography variant="caption" color="text.secondary">
          Management System
        </Typography>
      </Box>

      <Divider />

      <List sx={{ px: 2, py: 2 }}>
        <Typography
          variant="overline"
          color="text.secondary"
          sx={{ px: 2 }}
        >
          WORKSPACE
        </Typography>

        {navigationItems.map((item) => (
          <ListItemButton
            key={item.path}
            component={NavLink}
            to={item.path}
            onClick={() => setMobileOpen(false)}
            selected={location.pathname === item.path}
            sx={{
              borderRadius: 2,
              my: 0.5,

              '&.active': {
                backgroundColor: 'action.selected',
                color: 'primary.main',
              },

              '&.active .MuiListItemIcon-root': {
                color: 'primary.main',
              },
            }}
          >
            <ListItemIcon sx={{ minWidth: 42 }}>
              {item.icon}
            </ListItemIcon>

            <ListItemText
              primary={item.label}
              slotProps={{
                primary: {
                  fontSize: 14,
                  fontWeight: 600,
                },
              }}
            />
          </ListItemButton>
        ))}
      </List>
    </Box>
  )

  return (
    <Box sx={{ display: 'flex', minHeight: '100vh' }}>
      <AppBar
        position="fixed"
        color="inherit"
        elevation={0}
        sx={{
          width: {
            md: `calc(100% - ${DRAWER_WIDTH}px)`,
          },
          ml: {
            md: `${DRAWER_WIDTH}px`,
          },
          borderBottom: '1px solid',
          borderColor: 'divider',
          backgroundColor: 'background.paper',
        }}
      >
        <Toolbar>
          {!isDesktop && (
            <IconButton
              edge="start"
              onClick={() => setMobileOpen(true)}
              sx={{ mr: 2 }}
            >
              <MenuIcon />
            </IconButton>
          )}

          <Typography
            variant="h6"
            sx={{ flexGrow: 1 }}
          >
            {currentPage?.label || 'Inventory Management'}
          </Typography>

          <Typography
            variant="caption"
            color="text.secondary"
            sx={{ mr: 2 }}
          >
            Development mode
          </Typography>

          <Avatar sx={{ width: 34, height: 34 }}>
            A
          </Avatar>
        </Toolbar>
      </AppBar>

      <Box
        component="nav"
        sx={{ width: { md: DRAWER_WIDTH }, flexShrink: { md: 0 } }}
      >
        <Drawer
          variant="temporary"
          open={mobileOpen && !isDesktop}
          onClose={() => setMobileOpen(false)}
          ModalProps={{ keepMounted: true }}
          sx={{
            display: { xs: 'block', md: 'none' },
            '& .MuiDrawer-paper': {
              width: DRAWER_WIDTH,
              boxSizing: 'border-box',
            },
          }}
        >
          {drawerContent}
        </Drawer>

        <Drawer
          variant="permanent"
          open
          sx={{
            display: { xs: 'none', md: 'block' },
            '& .MuiDrawer-paper': {
              width: DRAWER_WIDTH,
              boxSizing: 'border-box',
              borderRight: '1px solid',
              borderColor: 'divider',
            },
          }}
        >
          {drawerContent}
        </Drawer>
      </Box>

      <Box
        component="main"
        sx={{
          flexGrow: 1,
          minWidth: 0,
          backgroundColor: 'background.default',
        }}
      >
        <Toolbar />

        <Box sx={{ p: { xs: 2, sm: 3, lg: 4 } }}>
          <Outlet />
        </Box>
      </Box>
    </Box>
  )
}