import {
  type RouteConfig,
  index,
  layout,
  prefix,
  route,
} from "@react-router/dev/routes"

export default [
  index("routes/home/route.tsx"),
  ...prefix("admin", [
    layout("routes/admin/layout.tsx", [
      index("routes/admin/endpoints/route.tsx"),
      route("rules", "routes/admin/rules/route.tsx"),
      route("connections", "routes/admin/connections/route.tsx"),
      route("home", "routes/admin/home-config.tsx"),
      route("stats", "routes/admin/stats/route.tsx"),
    ]),
  ]),
] satisfies RouteConfig
