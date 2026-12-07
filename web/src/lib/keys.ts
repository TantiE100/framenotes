export const keys = {
  me: ["me"] as const,
  limits: ["limits"] as const,
  meetings: ["meetings"] as const,
  search: (query: string) => ["search", query] as const,
  meeting: (scope: string) => ["meeting", scope] as const,
  part: (scope: string, part: string) => ["meeting", scope, part] as const,
  tasks: ["tasks"] as const,
  taskList: (status: string, owner: string, meeting: string) => ["tasks", "list", status, owner, meeting] as const,
  taskFilters: ["tasks", "filters"] as const,
  askSuggestions: ["ask", "suggestions"] as const,
  clip: (token: string) => ["clip", token] as const,
};
