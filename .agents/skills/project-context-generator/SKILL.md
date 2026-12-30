---
name: project-context-generator
description: Analyzes software repositories and generates or updates comprehensive PROJECT_CONTEXT.md documentation. Use when documenting, mapping, understanding, or extracting the actual architecture, technology stack, features, APIs, database, components, integrations, testing, and deployment configuration of backend, frontend, or full-stack projects.
compatibility: Designed for Google Antigravity and compatible coding agents with repository and filesystem access.
metadata:
  version: "1.0.0"
  category: documentation
  scope: backend-frontend-fullstack
---

# Project Context Generator

## 1. Purpose

Generate accurate, structured, and evidence-based technical documentation describing the actual state of the current software repository.

The primary output is:

`PROJECT_CONTEXT.md`

This document serves as a reusable technical reference for AI coding agents, developers, auditors, and other engineering workflows.

It should enable another AI agent to understand the project without unnecessarily repeating the entire repository discovery process.

This skill supports:

- Backend projects.
- Frontend projects.
- Full-stack projects.
- Monolithic applications.
- Modular applications.
- Microservices and distributed systems.
- Libraries, SDKs, and other software repositories.

The skill must be technology-agnostic.

Do not assume a specific programming language, framework, database, deployment provider, or architectural pattern.

## 2. Operating Modes

Determine the project type automatically through repository exploration.

### 2.1 Backend Mode

When the repository contains backend implementations, prioritize:

- Application architecture.
- API endpoints and routing.
- Business logic.
- Modules and services.
- Authentication and authorization.
- Database schema and relationships.
- Migrations and seeders.
- Middleware.
- Background jobs and queues.
- External integrations.
- Storage and file handling.
- Logging and error handling.
- Security mechanisms.
- Backend testing.
- Deployment and runtime configuration.

### 2.2 Frontend Mode

When the repository contains frontend implementations, prioritize:

- Framework and rendering strategy.
- Application structure.
- Pages and routes.
- Layouts and navigation.
- Components and component hierarchy.
- State management.
- API integration.
- Authentication and session handling.
- Route protection and authorization.
- Forms and validation.
- Styling and design systems.
- Asset management.
- SEO and accessibility.
- Performance optimization.
- Frontend testing.
- Build and deployment configuration.

### 2.3 Full-stack Mode

When both backend and frontend are present:

- Document both independently.
- Identify the relationship between their architectures.
- Document API contracts and communication.
- Identify authentication and session integration.
- Identify shared types, schemas, and validation rules.
- Document data flow between frontend, backend, and external services.
- Identify deployment boundaries and dependencies.
- Distinguish shared infrastructure from separate application responsibilities.

Do not force backend or frontend sections to contain irrelevant information.

## 3. Repository Discovery

Before generating documentation, explore the repository systematically.

### 3.1 Initial Discovery

Inspect:

- Root directory structure.
- Source directories.
- Main entry points.
- Package and dependency manifests.
- Build configuration.
- Environment examples.
- Application configuration.
- Existing documentation.
- Database and infrastructure directories.
- Test directories.
- CI/CD configuration.
- Deployment files.

Identify the actual project boundaries.

If the repository contains multiple applications, packages, or services, document their boundaries and relationships.

### 3.2 Technology Identification

Identify actual technologies from:

- Dependency manifests.
- Lockfiles.
- Source code imports.
- Framework configuration.
- Build tools.
- Runtime configuration.
- Deployment configuration.

Record versions when they can be verified.

Do not infer the actual installed version from an outdated README or an unverified statement.

### 3.3 Implementation Discovery

Follow actual application execution paths.

Inspect relevant source code to establish:

- Where the application starts.
- How requests or user interactions are handled.
- How modules communicate.
- How data is processed.
- How external services are accessed.
- How errors are handled.
- How authentication and authorization are enforced.

Do not document features based solely on filenames, folder names, comments, or documentation claims.

## 4. Documentation Requirements

Generate the following sections when relevant.

### 4.1 Project Overview

Document:

- Project name.
- Project type.
- Main purpose.
- Application responsibilities.
- Main capabilities.
- Current implementation state.

If the project's business purpose cannot be established, state that explicitly.

### 4.2 Technology Stack

Create a table containing:

| Category | Technology | Version | Purpose |
| -------- | ---------- | ------- | ------- |

Include relevant:

- Programming languages.
- Frameworks.
- Runtime environments.
- Databases.
- ORM or query builders.
- UI frameworks.
- Build tools.
- Package managers.
- Testing tools.
- Infrastructure technologies.

Do not include irrelevant transitive dependencies.

### 4.3 Architecture

Document:

- Architectural style.
- Main application layers.
- Module boundaries.
- Dependency relationships.
- Important design patterns.
- Execution flow.
- Data flow.
- External system interactions.

Clearly distinguish verified architecture from inferred design.

### 4.4 Repository Structure

Document important directories and files.

Use a directory tree where useful.

Explain the responsibilities of significant directories and modules.

Avoid listing every generated, vendor, cache, or irrelevant file.

### 4.5 Backend Documentation

When backend components exist, document:

**API & Routing**

- HTTP method.
- Endpoint URL.
- Handler or controller.
- Purpose.
- Authentication requirements.
- Authorization requirements.
- Relevant request and response structures.
- Validation and error behavior when verified.

Group endpoints by module or resource.

Inspect actual routing registrations rather than relying exclusively on API documentation.

**Modules & Business Logic**

- Module responsibilities.
- Main services.
- Business rules.
- Important workflows.
- Module dependencies.

**Authentication & Authorization**

- Authentication mechanism.
- Token or session lifecycle.
- Password hashing mechanism.
- Roles and permissions.
- Middleware and access-control enforcement.

Never expose actual secrets or credential values.

**Database**

- Database technology.
- Tables and entities.
- Important columns.
- Primary and foreign keys.
- Relationships.
- Indexes and constraints.
- Migration mechanisms.
- Seeder mechanisms.
- Initial system data.
- Database initialization.

Document only schema details that can be established from actual schema definitions or migrations.

**Other Backend Components**

- File uploads.
- Storage.
- Background jobs.
- Caching.
- Logging.
- Error handling.
- External APIs.
- Messaging and queues.
- Monitoring.

### 4.6 Frontend Documentation

When frontend components exist, document:

**Routing & Pages**

- Route URL.
- Page purpose.
- Layout.
- Authentication requirements.
- Authorization requirements.
- Implementation status.

**Components**

- Important shared components.
- Feature-specific components.
- Component responsibilities.
- Component relationships.

**State & Data**

- State management.
- Data fetching.
- API clients.
- Server and client state.
- Cache handling.
- Form validation.

**Authentication**

- Login and logout flow.
- Session persistence.
- Token handling.
- Protected routes.
- Authorization checks.

**UI & Presentation**

- Styling framework.
- Design system.
- Responsive behavior.
- Asset management.
- Accessibility.
- SEO implementation when relevant.

### 4.7 Features & Functionalities

Create a structured feature inventory.

Use this format:

| Feature | Module | Description | Status |
| ------- | ------ | ----------- | ------ |

Use only these statuses:

- IMPLEMENTED
- PARTIALLY IMPLEMENTED
- PLACEHOLDER
- NOT FOUND
- NOT VERIFIED

A feature is IMPLEMENTED only when its relevant implementation can be verified.

### 4.8 Integrations & Dependencies

Document important external services and internal integrations.

For each integration, include:

- Service or dependency name.
- Purpose.
- Integration location.
- Communication method.
- Relevant configuration.
- Dependency relationships.

Do not expose secret values.

### 4.9 Security

Document verifiable security implementations:

- Authentication.
- Authorization.
- Access control.
- Input validation.
- Password storage.
- Token and session security.
- Rate limiting.
- CORS.
- CSRF and XSS protections where applicable.
- SQL injection protections.
- File upload validation.
- Secrets management.
- Security headers.

Distinguish existing protections from missing or unverified protections.

This is documentation, not a replacement for a dedicated security audit.

### 4.10 Testing & Quality Assurance

Document:

- Testing frameworks.
- Unit tests.
- Integration tests.
- End-to-end tests.
- API tests.
- Test organization.
- Linting.
- Formatting.
- Static analysis.
- Build verification.
- Relevant commands.

If test commands are executed, record their actual results.

If they are not executed, do not claim that they pass.

### 4.11 Development & Deployment

Document:

- Local development requirements.
- Startup commands.
- Build commands.
- Test commands.
- Environment variable names and purposes.
- Required external services.
- Docker configuration.
- CI/CD pipelines.
- Deployment architecture.
- Runtime configuration.
- Database initialization.
- Storage and backup mechanisms when present.

Never copy actual credentials into the context document.

### 4.12 Known Limitations & Technical Debt

Record verified findings such as:

- Incomplete features.
- Placeholder implementations.
- Mock data.
- Unfinished integrations.
- Known technical limitations.
- Missing tests.
- Inconsistent documentation.
- Unverified functionality.

Do not invent issues.

### 4.13 Project Status

Provide a concise implementation summary:

- What is implemented.
- What is partially implemented.
- What is not implemented or not found.
- What remains unverified.
- What requires manual confirmation.

## 5. Evidence & Accuracy Rules

Accuracy takes priority over completeness.

Follow these rules:

1. Treat actual source code and configuration as the primary evidence of implementation.
2. Use migrations and schema definitions as evidence of database structure.
3. Use registered routes and handlers as evidence of API availability.
4. Use actual pages and routing configuration as evidence of frontend routes.
5. Use tests as evidence of tested behavior, not as automatic proof of complete correctness.
6. Distinguish implementation from intended architecture.
7. Distinguish confirmed facts from assumptions.
8. Do not invent endpoint URLs, component names, dependencies, or business rules.
9. Do not claim that an external integration works solely because configuration exists.
10. Include relevant file paths to make findings traceable.

When useful, use this evidence classification:

- VERIFIED: Directly confirmed in implementation or configuration.
- DOCUMENTED: Found in existing documentation but not independently verified.
- INFERRED: Reasonably inferred from implementation, but not directly established.
- NOT VERIFIED: Insufficient evidence.
- NOT FOUND: Not discovered after inspecting the relevant scope.

## 6. PROJECT_CONTEXT.md Creation & Update

### 6.1 New Documentation

If PROJECT_CONTEXT.md does not exist:

- Create it at the repository root.
- Use the documentation structure defined in this skill.
- Include only applicable sections.
- Clearly mark unavailable or unverified information.

### 6.2 Existing Documentation

If PROJECT_CONTEXT.md already exists:

- Read the existing document first.
- Compare it against current repository implementation.
- Preserve information that remains accurate.
- Update outdated information.
- Add newly discovered modules and features.
- Remove or correct demonstrably obsolete information.
- Preserve important historical or architectural decisions when still relevant.
- Do not blindly overwrite the existing document.

The updated document must represent the current project state.

### 6.3 Documentation Scope

Do not generate unnecessary secondary documents.

The primary deliverable is PROJECT_CONTEXT.md.

Do not create additional documentation files unless explicitly requested.

## 7. Execution Workflow

Follow these steps:

### Step 1 — Repository Classification

Identify whether the repository is Backend, Frontend, Full-stack, or another type.

### Step 2 — Repository Exploration

Inspect relevant source code, configuration, dependencies, tests, and documentation.

### Step 3 — Information Extraction

Collect technical facts and map them to the documentation structure.

### Step 4 — Evidence Verification

Cross-check important findings against actual implementations.

### Step 5 — Documentation Generation

Create or update PROJECT_CONTEXT.md.

### Step 6 — Documentation Review

Check:

- Technical accuracy.
- Section consistency.
- Missing important information.
- Incorrect endpoint or route descriptions.
- Outdated dependencies.
- Secret exposure.
- Contradictions.
- Unverified claims.

### Step 7 — Completion Report

Report the result to the user.

## 8. Execution Constraints

Unless explicitly authorized otherwise:

- Do not modify application source code.
- Do not modify database schemas or migrations.
- Do not modify environment configuration.
- Do not install dependencies.
- Do not change package versions.
- Do not run destructive commands.
- Do not perform refactoring.
- Do not fix discovered bugs.
- Do not modify existing documentation other than PROJECT_CONTEXT.md.
- Do not expose secrets or sensitive credentials.

Only create or update PROJECT_CONTEXT.md.

## 9. Final Output

After completing the task, provide:

1. Project classification.
2. Main technologies identified.
3. Main areas of the repository inspected.
4. Documentation sections generated.
5. Important findings.
6. Information that could not be verified.
7. Any discrepancies between existing documentation and actual implementation.
8. Confirmation that no application source code was modified.
9. Location of the generated or updated PROJECT_CONTEXT.md.

Do not claim complete repository coverage if some relevant areas could not be inspected.

## 10. Quality Standard

The final PROJECT_CONTEXT.md must be:

- Accurate.
- Structured.
- Technology-agnostic.
- Evidence-based.
- Easy to navigate.
- Useful for future AI coding agents.
- Representative of the actual implementation.
- Maintainable as the project evolves.

The objective is not to produce the longest possible documentation.

The objective is to produce the most useful and reliable technical representation of the repository.
