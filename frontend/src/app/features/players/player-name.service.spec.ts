import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ClerkService } from '../../core/auth/clerk.service';
import { PlayerNameService } from './player-name.service';

class FakeClerkService {
  readonly role = signal<string | null>('admin');
  readonly playerId = signal<string | null>(null);
}

describe('PlayerNameService', () => {
  let httpMock: HttpTestingController;

  function configure(role: string | null): void {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: ClerkService, useClass: FakeClerkService },
      ],
    });
    TestBed.inject(ClerkService).role.set(role);
    httpMock = TestBed.inject(HttpTestingController);
  }

  afterEach(() => {
    httpMock.verify();
  });

  it('loads the squad once and resolves names by player id', () => {
    configure('admin');
    const service = TestBed.inject(PlayerNameService);

    service.load();
    service.load();

    const request = httpMock.expectOne(
      (r) => r.url === '/api/v1/players' && r.params.get('limit') === '200',
    );
    request.flush({
      items: [
        { id: 'player-1', full_name: 'Synthetic Keeper' },
        { id: 'player-2', full_name: 'Synthetic Defender' },
      ],
      total: 2,
      limit: 200,
      offset: 0,
    });

    expect(service.nameFor('player-1')).toBe('Synthetic Keeper');
    expect(service.nameFor('player-2')).toBe('Synthetic Defender');
    expect(service.nameFor('player-3')).toBeNull();
  });

  it('does not request the squad for a role that may not read it', () => {
    configure('player');
    const service = TestBed.inject(PlayerNameService);

    service.load();

    httpMock.expectNone((r) => r.url === '/api/v1/players');
    expect(service.nameFor('player-1')).toBeNull();
  });

  it('keeps working when the squad cannot be read', () => {
    configure('admin');
    const service = TestBed.inject(PlayerNameService);

    service.load();
    httpMock
      .expectOne((r) => r.url === '/api/v1/players')
      .flush({ error: { code: 'forbidden', message: 'no' } }, { status: 403, statusText: 'Forbidden' });

    expect(service.nameFor('player-1')).toBeNull();
  });
});
