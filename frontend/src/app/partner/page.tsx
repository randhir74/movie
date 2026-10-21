import { PagePlaceholder } from "@/components/layout/page-placeholder";

// Backend partner auth isn't implemented yet (see backend/cmd/api/main.go).
export default function PartnerDashboardPage() {
  return (
    <PagePlaceholder title="Filmmaker dashboard" note="Projects, review status and fundraising." />
  );
}
