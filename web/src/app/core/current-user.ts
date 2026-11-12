import { Injectable, computed, effect, signal } from '@angular/core';
import { Role, User } from './models';

const DEMO_USERS = { client: 'Lucía Rojas', editor: 'Mateo Quispe' };

const STORAGE_KEY = 'framenotes.poc.role';

@Injectable({ providedIn: 'root' })
export class CurrentUser {
  readonly role = signal<Role>((localStorage.getItem(STORAGE_KEY) as Role) ?? 'client');
  readonly user = computed<User>(() => ({ name: DEMO_USERS[this.role()], role: this.role() }));
  readonly isClient = computed(() => this.role() === 'client');

  constructor() {
    effect(() => localStorage.setItem(STORAGE_KEY, this.role()));
  }
}
