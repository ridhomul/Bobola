import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ClerkService } from './clerk.service';
import { Permission, PermissionsService } from './permissions.service';

class FakeClerkService {
  readonly role = signal<string | null>(null);
  readonly playerId = signal<string | null>(null);
}

describe('PermissionsService', () => {
  let clerk: FakeClerkService;
  let permissions: PermissionsService;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [{ provide: ClerkService, useClass: FakeClerkService }],
    });
    clerk = TestBed.inject(ClerkService) as unknown as FakeClerkService;
    permissions = TestBed.inject(PermissionsService);
  });

  it('denies everything without a role', () => {
    expect(permissions.can('player:read')).toBe(false);
  });

  it('mirrors the admin, coach, and player matrices', () => {
    const cases: [string, Permission, boolean][] = [
      ['admin', 'player:archive', true],
      ['admin', 'medical:read', true],
      ['coach', 'player:create', true],
      ['coach', 'player:archive', false],
      ['coach', 'medical:summary', true],
      ['coach', 'medical:read', false],
      ['director', 'contract:read', true],
      ['director', 'medical:read', false],
      ['scout', 'medical:summary', false],
      ['medical', 'medical:write', true],
      ['medical', 'contract:read', false],
      ['player', 'player:own', true],
      ['player', 'player:read', false],
      ['player', 'contract:own', true],
      ['player', 'contract:read', false],
    ];

    for (const [role, permission, want] of cases) {
      clerk.role.set(role);
      expect(permissions.can(permission), `${role}/${permission}`).toBe(want);
    }
  });

  it('scopes own-player checks to the signed player id', () => {
    clerk.role.set('player');
    clerk.playerId.set('player-1');

    expect(permissions.isOwnPlayer('player-1')).toBe(true);
    expect(permissions.isOwnPlayer('player-2')).toBe(false);
    expect(permissions.isOwnPlayer(null)).toBe(false);
  });
});
