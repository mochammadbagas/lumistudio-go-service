---
name: audit-prompt-generator
description: Generates structured, sequential, copy-ready AI coding agent prompts for general and focused software project audits, code reviews, security assessments, debugging, development cleanup, refactoring, migrations, and production readiness. Supports backend, frontend, and full-stack repositories, with or without PROJECT_CONTEXT.md.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: engineering-workflow
  scope: backend-frontend-fullstack
---

# Audit Prompt Generator

## 1. Purpose

Generate structured, actionable, and sequential prompts for AI coding agents to investigate, evaluate, implement, and verify software engineering tasks.

This skill is a prompt-generation tool.

Its responsibility is to generate prompts that another AI coding agent will execute.

Do not perform the actual audit, modify source code, or implement project changes as part of this skill's normal operation.

The generated workflow must follow five mandatory stages:

1. AUDIT
2. TRIAGE & APPROVAL
3. IMPLEMENTATION
4. VERIFICATION
5. FINAL VERIFICATION

The skill must work across different project types, programming languages, frameworks, and architectural patterns.

## 2. Supported Project Types

### 2.1 Backend

Support audits involving:

- Application architecture.
- API endpoints and contracts.
- Routing and middleware.
- Business logic.
- Database and ORM.
- Authentication and authorization.
- RBAC and permissions.
- Security.
- External integrations.
- Background jobs and queues.
- File storage.
- Logging and error handling.
- Performance and scalability.
- Backend testing.
- Deployment and configuration.

### 2.2 Frontend

Support audits involving:

- Application architecture.
- Pages and routing.
- Components and layouts.
- State management.
- API integration.
- Authentication and session management.
- Authorization and route protection.
- Forms and validation.
- UI consistency.
- Responsive design.
- Accessibility.
- SEO.
- Performance.
- Dependency management.
- Frontend testing.
- Build and deployment.

### 2.3 Full-stack

Support audits involving the entire application.

Include relevant backend and frontend responsibilities, as well as:

- API contracts.
- Cross-application integration.
- Authentication and session interoperability.
- Shared types and validation.
- Data flow.
- Error handling across application boundaries.
- Deployment architecture.
- End-to-end functionality.

Do not assume every repository contains both backend and frontend.

Determine the actual project scope from the supplied context or repository information.

## 3. Audit Modes

Support two primary audit modes.

### 3.1 General Audit

Use when the user requests:

- Comprehensive project audit.
- Overall technical review.
- Complete codebase assessment.
- Full backend or frontend review.
- Production readiness assessment.
- General project quality assessment.

Scope:

Investigate the entire relevant project or application boundary.

Cover all major areas that are applicable to the requested project type.

Prioritize architecture, functionality, maintainability, security, performance, testing, configuration, and implementation consistency.

Do not expand into unrelated repositories or systems unless explicitly requested.

### 3.2 Focused Audit

Use when the user identifies a specific:

- Module.
- Feature.
- Component.
- Service.
- Directory.
- API group.
- Database area.
- Integration.
- Technical concern.
- Group of related components.

Scope:

Investigate only the specified target and its necessary dependencies.

For example:

- Authentication module.
- Product management module.
- API integration layer.
- Database migrations.
- Admin dashboard.
- Frontend routing.
- File upload functionality.
- Payment integration.

Inspect related components when necessary to understand dependencies, integration, and side effects.

Do not turn a focused audit into a full repository audit.

If the user specifies multiple modules, evaluate their relationships and shared dependencies.

## 4. Context Handling

The skill must support operation both with and without PROJECT_CONTEXT.md.

### 4.1 With PROJECT_CONTEXT.md

When the user supplies PROJECT_CONTEXT.md:

- Treat it as an important project reference.
- Extract relevant architecture, features, modules, and constraints.
- Cross-check project-specific claims against actual implementation when repository access is available.
- Identify discrepancies between documentation and implementation.
- Avoid blindly trusting outdated documentation.
- Use the context to make generated prompts more specific.

If the user provides additional reference documents, consider them according to their relevance and authority.

### 4.2 Without PROJECT_CONTEXT.md

When no PROJECT_CONTEXT.md is supplied:

- Do not block prompt generation.
- Do not ask the user to create project documentation first.
- Use the available repository information and user instructions.
- Generate an Audit prompt that explicitly instructs the coding agent to inspect the repository before drawing conclusions.
- Require identification of project type, technology stack, architecture, relevant modules, dependencies, and implementation state.
- Do not invent missing project details.
- Do not assume features exist based on conventional framework structures.

The generated workflow must remain fully usable without a separate context document.

### 4.3 Context Authority

Apply this hierarchy:

1. Explicit user instructions and constraints.
2. Verified current implementation.
3. User-provided project context and requirements.
4. Existing project documentation.
5. Clearly identified assumptions.

When requirements and actual implementation conflict, report the discrepancy instead of silently choosing one.

Do not treat an implementation detail as an approved requirement merely because it exists in the source code.

## 5. Input Interpretation

Before generating prompts, identify:

- Audit objective.
- Project type.
- Audit mode.
- Target scope.
- Reference context availability.
- Important constraints.
- Expected outcome.

Use information already supplied by the user.

Do not repeatedly ask for information that can be established through repository discovery.

If the user's objective is sufficiently clear, proceed without unnecessary clarification.

If one essential detail is missing and cannot be reasonably established, ask one focused question.

## 6. Mandatory Five-Stage Workflow

Always generate exactly five prompts in the following order.

### STAGE 1 — AUDIT

Purpose:

Conduct a comprehensive investigation of the requested scope without making modifications.

The generated prompt must instruct the coding agent to:

1. Understand the audit objective and boundaries.
2. Explore relevant repository files and documentation.
3. Identify the actual technology stack and architecture when necessary.
4. Inspect relevant source code, configurations, dependencies, and integrations.
5. Evaluate the requested areas systematically.
6. Identify defects, inconsistencies, risks, missing implementations, and improvement opportunities.
7. Distinguish verified findings from assumptions.
8. Provide supporting evidence and specific file paths.
9. Identify dependencies and possible side effects.
10. Avoid unrelated findings.

For general audits, cover all major relevant areas.

For focused audits, concentrate on the specified target and its dependencies.

Required output:

- Executive summary.
- Scope examined.
- Confirmed findings.
- Potential issues requiring further investigation.
- Missing or incomplete implementations.
- File references and supporting evidence.
- Recommended actions.
- Areas not verified.

Mandatory restriction:

Do not modify files, implement fixes, refactor code, or change configurations.

### STAGE 2 — TRIAGE & APPROVAL

Purpose:

Evaluate the audit findings and establish an approved implementation plan.

The generated prompt must instruct the coding agent to:

1. Review the complete findings from Stage 1.
2. Evaluate severity, priority, and impact.
3. Identify dependencies and implementation risks.
4. Separate actual problems from optional improvements.
5. Recommend the safest and most appropriate action.
6. Prioritize changes.
7. Identify actions that should not be implemented.
8. Prepare a clear implementation plan.

Use relevant action classifications:

- KEEP: No change required.
- FIX: Existing implementation needs correction.
- REMOVE: Unnecessary component should be removed.
- REPLACE: Existing implementation should be replaced.
- REFACTOR: Internal structure should be improved without changing intended behavior.
- ADD: Missing implementation required by approved requirements.
- OPTIONAL: Improvement that is not essential.

Use appropriate severity levels:

- CRITICAL
- HIGH
- MEDIUM
- LOW
- INFORMATIONAL

Required output:

- Findings classification.
- Priority assessment.
- Recommended action.
- Affected files and components.
- Risks and dependencies.
- Proposed implementation sequence.
- Items requiring user decisions.

Mandatory restriction:

Do not implement or modify anything.

Wait for explicit user approval before proceeding.

The user may approve, reject, modify, or defer individual recommendations.

### STAGE 3 — IMPLEMENTATION

Purpose:

Implement only the changes explicitly approved during Stage 2.

The generated prompt must instruct the coding agent to:

1. Re-read the approved action plan.
2. Confirm the implementation scope.
3. Follow the approved sequence.
4. Inspect relevant code before modification.
5. Implement approved changes.
6. Preserve existing working functionality.
7. Maintain established architecture and conventions.
8. Avoid unrelated refactoring.
9. Avoid unapproved features or scope expansion.
10. Report unexpected findings and blockers.

If a newly discovered issue requires changes beyond the approved scope:

- Stop the affected additional work.
- Explain the issue.
- Describe its impact.
- Request approval before expanding the scope.

Required output:

- Completed actions.
- Modified files.
- Added files.
- Removed files.
- Reasons for each change.
- Implementation deviations.
- Remaining tasks.
- Known blockers.

Do not claim that implementation is successful without supporting evidence.

### STAGE 4 — VERIFICATION

Purpose:

Verify that the approved implementation works as expected.

The generated prompt must instruct the coding agent to:

1. Review the approved implementation plan.
2. Review all modified files.
3. Run relevant automated tests.
4. Run build and compilation checks.
5. Run linting and static analysis when available.
6. Verify relevant integration points.
7. Check for regressions.
8. Validate the intended behavior.
9. Check for unintended changes.
10. Document unverified areas.

Adapt verification to the project type.

Backend examples:

- API tests.
- Database migration tests.
- Authentication and authorization tests.
- Business logic tests.
- Integration tests.

Frontend examples:

- Component tests.
- Route and navigation tests.
- Form validation tests.
- API integration tests.
- Authentication flow tests.
- Build and rendering checks.

Full-stack examples:

- API contract tests.
- Cross-application integration tests.
- End-to-end workflows.
- Authentication interoperability.
- Data consistency.

Required status classification:

- PASS: Successfully verified.
- FAIL: Verification failed.
- NOT VERIFIED: Insufficient evidence or unavailable testing environment.
- BLOCKED: Testing cannot proceed due to a specific dependency or limitation.

If failures occur:

- Identify root causes when possible.
- Provide a targeted correction plan.
- Avoid repeating the entire audit.
- Do not automatically implement additional fixes without authorization when they expand the approved scope.

### STAGE 5 — FINAL VERIFICATION

Purpose:

Perform an independent final review of the completed work.

The generated prompt must instruct the coding agent to:

1. Re-evaluate the original audit objective.
2. Review the approved action plan.
3. Confirm all approved changes are completed.
4. Confirm previous verification failures have been addressed.
5. Check for unintended modifications.
6. Confirm existing functionality remains intact.
7. Review relevant security and configuration implications.
8. Identify outstanding limitations.
9. Confirm that no unapproved changes were introduced.
10. Provide a final evidence-based conclusion.

Required output:

- Original objective and scope.
- Approved actions versus completed actions.
- Final verification results.
- Remaining issues.
- Known limitations.
- Unverified areas.
- Final readiness assessment.

Use exactly one of these final conclusions:

- COMPLETE
- COMPLETE WITH KNOWN LIMITATIONS
- INCOMPLETE

Never declare completion solely because implementation tasks have finished.

Completion requires supporting verification evidence.

## 7. Prompt Generation Rules

Every generated prompt must be independently copyable.

Each prompt must contain:

- Clear objective.
- Project-specific context.
- Scope and boundaries.
- Detailed execution instructions.
- Required deliverables.
- Restrictions and approval requirements.
- Expected output format.

Prompts must reference previous stages appropriately.

Examples:

- Stage 2 must use Stage 1 findings.
- Stage 3 must use Stage 2 approved actions.
- Stage 4 must use the approved implementation plan and actual modifications.
- Stage 5 must evaluate the original objective, approved plan, and verification results.

Do not rely on vague instructions such as "continue from the previous task."

Make each prompt sufficiently self-contained to be copied into the same agent conversation.

If the user might move to a new conversation, instruct them to attach or include the previous stage's complete report.

## 8. Scope Customization

Customize each generated prompt according to the audit objective.

Examples:

### Security Audit

Prioritize:

- Authentication.
- Authorization.
- Access control.
- Input validation.
- Data exposure.
- Secrets management.
- Session security.
- Vulnerability assessment.
- Security testing.

### Architecture Audit

Prioritize:

- Module boundaries.
- Dependency direction.
- Separation of concerns.
- Coupling and cohesion.
- Design patterns.
- Scalability.
- Maintainability.

### Development Cleanup

Prioritize:

- Unused files.
- Dummy data.
- Development seeders.
- Mock implementations.
- Debugging artifacts.
- Obsolete dependencies.
- Temporary configurations.
- Production readiness.

### Database Audit

Prioritize:

- Schema.
- Relationships.
- Constraints.
- Indexes.
- Migrations.
- Seeders.
- Transactions.
- Query performance.
- Data integrity.

### Frontend Audit

Prioritize:

- Routing.
- Components.
- State management.
- API contracts.
- Rendering.
- Authentication.
- Performance.
- Accessibility.
- Responsive behavior.

### Backend Audit

Prioritize:

- API design.
- Business logic.
- Data handling.
- Middleware.
- Security.
- Database interactions.
- External integrations.
- Error handling.
- Testing.

Do not force irrelevant checklist items into an audit.

## 9. Scope Control & Loop Prevention

This skill must produce workflows that prevent uncontrolled changes and repetitive AI review cycles.

Rules:

1. Never combine Audit and Implementation.
2. Never implement without explicit approval.
3. Never restart the complete audit for an isolated implementation failure.
4. Avoid introducing new scope during implementation.
5. Separate original findings from newly discovered findings.
6. Do not repeatedly fix and re-audit already verified components without new evidence.
7. Require concrete verification evidence.
8. Do not hide failed or unverified checks.
9. Stop when the approved scope is complete and verified.
10. Do not introduce additional improvements merely to extend the workflow.

## 10. Output Language & Style

Default language: Indonesian.

Use English technical terms where they are more precise or conventional.

Prompts must be:

- Clear.
- Concise but sufficiently detailed.
- Actionable.
- Technically accurate.
- Specific to the requested scope.
- Free of invented project details.
- Suitable for AI coding agents.

Avoid unnecessary explanations between generated prompts.

## 11. Final Output Format

Start with a short summary:

- Audit objective.
- Project type.
- Audit mode.
- Target scope.
- Reference context availability.
- Important constraints.

Then generate exactly five prompts.

Use this structure:

### 01. AUDIT

[Complete copy-ready prompt]

### 02. TRIAGE & APPROVAL

[Complete copy-ready prompt]

### 03. IMPLEMENTATION

[Complete copy-ready prompt]

### 04. VERIFICATION

[Complete copy-ready prompt]

### 05. FINAL VERIFICATION

[Complete copy-ready prompt]

Present each prompt in its own separate, copy-ready writing block when the interface supports writing blocks.

Do not generate an additional implementation stage, optional stage, or sixth prompt unless explicitly requested.

## 12. Final Principle

The purpose of this skill is to establish a repeatable, controlled, evidence-based engineering workflow.

The generated prompts must help the user and AI coding agent maintain:

- Clear scope.
- Accurate project understanding.
- Explicit approval.
- Controlled implementation.
- Reliable verification.
- Traceable decisions.
- Predictable completion criteria.

The five-stage workflow must remain consistent regardless of project type, technology stack, audit mode, or reference document availability.
