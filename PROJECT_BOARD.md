# Project Board & Workflow

DebtRadar was built using an Agile-style ticketed workflow via **GitHub
Issues and Projects** (a Kanban board with Backlog / In Progress / Done
columns), rather than a full Jira/Confluence stack — but the process
mirrors the same practice this role asks for:

- Each unit of work (e.g. "Add severity filtering to list endpoint,"
  "Write Terraform for Cloud Run backend service") was tracked as a
  GitHub Issue using the `debt-item` / `feature` templates in
  `.github/ISSUE_TEMPLATE/`.
- Issues moved through a **Backlog → In Progress → Done** board,
  the same three-stage flow the DebtRadar app itself models for
  technical debt items — the tool's domain model and the process used
  to build it are the same shape on purpose.
- Design notes and architecture decisions (why REST over gRPC for the
  demo, why Cloud Run over GKE, coverage-gate threshold rationale) are
  written up in this repo's docs rather than a separate wiki — the
  Confluence-equivalent for a single-repo project this size.

**Honest scope note:** this repo does not include live Jira/Confluence
tickets, since it was built independently rather than on a team using
those specific tools. The workflow shown here is the same Agile ticketing
discipline, implemented with GitHub's native equivalents.
