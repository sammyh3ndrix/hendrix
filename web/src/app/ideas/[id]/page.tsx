import { Suspense } from "react";
import { WorkspaceRoute } from "@/components/workspace";

export default function Page() {
  return (
    <Suspense fallback={null}>
      <WorkspaceRoute />
    </Suspense>
  );
}
