import { TestBed } from '@angular/core/testing';
import { RuntimeConfigService } from './runtime-config.service';

describe('RuntimeConfigService', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('loads the Clerk publishable key', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ clerkPublishableKey: 'pk_test_example' }),
      }),
    );

    const service = TestBed.inject(RuntimeConfigService);
    await service.load();

    expect(service.clerkPublishableKey).toBe('pk_test_example');
  });

  it('leaves the key empty when the config request fails', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, json: async () => ({}) }));

    const service = TestBed.inject(RuntimeConfigService);
    await service.load();

    expect(service.clerkPublishableKey).toBe('');
  });

  it('leaves the key empty when fetch throws', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')));

    const service = TestBed.inject(RuntimeConfigService);
    await service.load();

    expect(service.clerkPublishableKey).toBe('');
  });
});
