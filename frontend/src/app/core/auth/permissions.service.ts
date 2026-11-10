import { Injectable, inject } from '@angular/core';
import { ClerkService } from '../auth/clerk.service';

export type Permission =
  | 'player:read'
  | 'player:own'
  | 'player:create'
  | 'player:update'
  | 'player:archive'
  | 'performance:read'
  | 'performance:own'
  | 'performance:create'
  | 'performance:update'
  | 'match:read'
  | 'match:create'
  | 'match:update'
  | 'medical:summary'
  | 'medical:read'
  | 'medical:own'
  | 'medical:write'
  | 'contract:summary'
  | 'contract:read'
  | 'contract:own'
  | 'contract:write'
  | 'audit:read';

const ROLE_PERMISSIONS: Record<string, ReadonlySet<Permission>> = {
  admin: new Set<Permission>([
    'player:read',
    'player:create',
    'player:update',
    'player:archive',
    'performance:read',
    'performance:create',
    'performance:update',
    'match:read',
    'match:create',
    'match:update',
    'medical:read',
    'medical:write',
    'contract:read',
    'contract:write',
    'audit:read',
  ]),
  director: new Set<Permission>([
    'player:read',
    'performance:read',
    'match:read',
    'medical:summary',
    'contract:read',
    'contract:write',
  ]),
  coach: new Set<Permission>([
    'player:read',
    'player:create',
    'player:update',
    'performance:read',
    'performance:create',
    'performance:update',
    'match:read',
    'match:create',
    'match:update',
    'medical:summary',
    'contract:summary',
  ]),
  scout: new Set<Permission>(['player:read', 'performance:read', 'match:read']),
  medical: new Set<Permission>([
    'player:read',
    'performance:read',
    'match:read',
    'medical:read',
    'medical:write',
  ]),
  player: new Set<Permission>([
    'player:own',
    'performance:own',
    'match:read',
    'medical:own',
    'contract:own',
  ]),
};

/** Role-to-permission checks mirroring ADR-0005. */
@Injectable({ providedIn: 'root' })
export class PermissionsService {
  private readonly clerk = inject(ClerkService);

  can(permission: Permission): boolean {
    const role = this.clerk.role();
    if (!role) {
      return false;
    }
    return ROLE_PERMISSIONS[role]?.has(permission) ?? false;
  }

  isOwnPlayer(playerId: string | null | undefined): boolean {
    const own = this.clerk.playerId();
    return Boolean(own && playerId && own === playerId);
  }

  canReadMedicalFull(): boolean {
    return this.can('medical:read') || this.can('medical:own');
  }

  canReadMedical(): boolean {
    return this.canReadMedicalFull() || this.can('medical:summary');
  }

  canReadContractFull(): boolean {
    return this.can('contract:read');
  }

  canReadContract(): boolean {
    return this.canReadContractFull() || this.can('contract:summary') || this.can('contract:own');
  }
}
