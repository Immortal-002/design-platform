# AI Design Platform

## Purpose

Build a structured design platform where users create software
architectures themselves and AI acts as an optional design partner.

AI should assist when requested, explain its suggestions, and
never directly modify the user's design.

## Architecture

- Backend: Go
- Frontend: React and TypeScript
- Database: PostgreSQL
- Canvas: React Flow
- Deployment: Docker Compose initially
- Architecture: Modular monolith

## First Build Milestone

1. Create and open a project.
2. Add a service component.
3. Move and rename components.
4. Delete components.
5. Save and reload the design.
6. Implement atomic changes, validation, history and idempotency.

The first milestone uses one fixed development user.
Real authentication is introduced later.

## Deferred from First Milestone

- AI integration
- Live collaboration
- Redis coordination
- Image generation
- Invitations
- Reusable design library
- Table editor

These remain part of the broader V1 roadmap.

## Development Method

Every development day follows:

1. Learn
2. Design
3. Build
4. Prove
5. Log

The developer writes and understands the core logic.
AI assistance is documented and every implementation is tested.

## Reference Specification

The detailed architecture and build plan is maintained
separately as the 47-page project specification.

This file records the active implementation scope.
