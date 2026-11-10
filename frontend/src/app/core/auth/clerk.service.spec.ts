import { TestBed } from '@angular/core/testing';
import { ClerkService } from './clerk.service';
import { RuntimeConfigService } from '../config/runtime-config.service';

class FakeRuntimeConfig {
  clerkPublishableKey = '';
}

describe('ClerkService', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    delete (window as { __internal_ClerkUICtor?: unknown }).__internal_ClerkUICtor;
  });

  it('reports a configuration error when the key is missing', async () => {
    TestBed.configureTestingModule({
      providers: [{ provide: RuntimeConfigService, useClass: FakeRuntimeConfig }],
    });

    const service = TestBed.inject(ClerkService);
    await service.initialize();

    expect(service.ready()).toBe(false);
    expect(service.error()).toContain('not configured');
    expect(await service.token()).toBeNull();
  });

  it('does not initialize without a valid publishable key', async () => {
    const config = new FakeRuntimeConfig();
    config.clerkPublishableKey = 'not-a-clerk-key';

    TestBed.configureTestingModule({
      providers: [{ provide: RuntimeConfigService, useValue: config }],
    });

    const service = TestBed.inject(ClerkService);
    await service.initialize();

    expect(service.ready()).toBe(false);
    expect(service.error()).toContain('Could not initialize');
  });
});
