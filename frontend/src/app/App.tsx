import { useAuth } from "./AuthProvider";
import { AppLayout } from "./AppLayout";
import { useRoute } from "./router";
import { LoginPage } from "../features/auth/pages/LoginPage";
import { DashboardPage } from "../features/dashboard/pages/DashboardPage";
import { ContactsPage } from "../features/contacts/pages/ContactsPage";
import { CompaniesPage } from "../features/companies/pages/CompaniesPage";
import { LeadsPage } from "../features/leads/pages/LeadsPage";
import { DealsPage } from "../features/deals/pages/DealsPage";
import { ActivitiesPage } from "../features/activities/pages/ActivitiesPage";
import { TicketsPage } from "../features/tickets/pages/TicketsPage";
import { AutomationPage } from "../features/automation/pages/AutomationPage";
import { ImportsPage } from "../features/imports/pages/ImportsPage";
import { SearchPage } from "../features/search/pages/SearchPage";
import { AdminPage } from "../features/admin/pages/AdminPage";
import { EmptyState } from "../components/ui/EmptyState";

export function App() {
  const { user } = useAuth();
  const route = useRoute();
  if (!user) return <LoginPage />;
  let page;
  switch (route.path) {
    case "/":
    case "/dashboard": page = <DashboardPage />; break;
    case "/contacts": page = <ContactsPage />; break;
    case "/companies": page = <CompaniesPage />; break;
    case "/leads": page = <LeadsPage />; break;
    case "/deals": page = <DealsPage />; break;
    case "/activities": page = <ActivitiesPage />; break;
    case "/tickets": page = <TicketsPage />; break;
    case "/automation": page = <AutomationPage />; break;
    case "/imports": page = <ImportsPage />; break;
    case "/search": page = <SearchPage keyword={route.query.get("q") ?? ""} />; break;
    case "/admin": page = <AdminPage />; break;
    default:
      page = <EmptyState title="Không tìm thấy trang" hint="Đường dẫn không tồn tại trong ForgeCRM." />;
  }
  return <AppLayout path={route.path}>{page}</AppLayout>;
}
