import { ChangeDetectionStrategy, Component, input, model } from "@angular/core";

export interface TabItem {
  readonly id: string;
  readonly label: string;
  readonly count?: number | null;
}

@Component({
  selector: "fn-tabs",
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="list" role="tablist" [attr.aria-label]="label()">
      @for (tab of tabs(); track tab.id) {
        <button
          type="button"
          role="tab"
          class="tab"
          [id]="'tab-' + tab.id"
          [attr.aria-selected]="tab.id === active()"
          [attr.aria-controls]="'panel-' + tab.id"
          [class.active]="tab.id === active()"
          (click)="active.set(tab.id)"
        >
          {{ tab.label }}
          @if (tab.count) {
            <span class="count mono">{{ tab.count }}</span>
          }
        </button>
      }
    </div>
  `,
  styles: `
    .list {
      display: flex;
      gap: 2px;
      padding: 0 6px;
      overflow-x: auto;
      border-bottom: 1px solid var(--border);
      scrollbar-width: none;
    }
    .tab {
      position: relative;
      display: inline-flex;
      align-items: center;
      gap: 5px;
      min-height: 44px;
      padding: 0 7px;
      background: none;
      border: 0;
      color: var(--ink-soft);
      font-size: 14px;
      font-weight: 550;
      white-space: nowrap;
      transition: color var(--fast) var(--ease);
    }
    .tab::after {
      content: "";
      position: absolute;
      left: 8px;
      right: 8px;
      bottom: -1px;
      height: 2px;
      background: var(--accent);
      border-radius: 2px;
      transform: scaleX(0);
      transition: transform var(--slow) var(--ease);
    }
    .tab:hover {
      color: var(--ink);
    }
    .tab.active {
      color: var(--ink);
    }
    .tab.active::after {
      transform: scaleX(1);
    }
    .count {
      padding: 1px 6px;
      background: var(--accent-soft);
      color: var(--accent);
      border-radius: 999px;
      font-size: 12px;
    }
  `,
})
export class Tabs {
  readonly tabs = input.required<readonly TabItem[]>();
  readonly label = input.required<string>();
  readonly active = model.required<string>();
}
