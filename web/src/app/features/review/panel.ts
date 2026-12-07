import { ChangeDetectionStrategy, Component, computed, inject } from "@angular/core";
import { type TabItem, Tabs } from "../../shared/tabs";
import { Assistant } from "./assistant";
import { Changes } from "./changes";
import { Comments } from "./comments";
import { ReviewStore, type TabId } from "./store";
import { Transcript } from "./transcript";

@Component({
  selector: "fn-panel",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Assistant, Changes, Comments, Tabs, Transcript],
  template: `
    <fn-tabs label="Panel de revisión" [tabs]="items()" [active]="store.tab()" (activeChange)="select($event)" />
    <div class="content" role="tabpanel" [id]="'panel-' + store.tab()" [attr.aria-labelledby]="'tab-' + store.tab()">
      @switch (store.tab()) {
        @case ("comments") {
          <fn-comments class="pane" animate.enter="fade-in" />
        }
        @case ("changes") {
          <fn-changes class="pane" animate.enter="fade-in" />
        }
        @case ("transcript") {
          <fn-transcript class="pane" animate.enter="fade-in" />
        }
        @case ("assistant") {
          <fn-assistant class="pane" animate.enter="fade-in" />
        }
      }
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
      height: 100%;
      background: var(--surface);
    }
    .content {
      flex: 1;
      min-height: 0;
      overflow-y: auto;
    }
    .pane {
      display: block;
      min-height: 100%;
    }
    fn-transcript.pane,
    fn-assistant.pane {
      height: 100%;
      min-height: 0;
    }
    @media (max-width: 959px) {
      .content {
        min-height: 360px;
        max-height: none;
        overflow: visible;
      }
      fn-transcript.pane,
      fn-assistant.pane {
        height: 460px;
      }
    }
  `,
})
export class Panel {
  protected readonly store = inject(ReviewStore);

  protected readonly items = computed<TabItem[]>(() => [
    { id: "comments", label: "Comentarios", count: this.store.commentList().length },
    { id: "changes", label: "Cambios", count: this.store.taskList().filter((task) => task.status === "open").length },
    { id: "transcript", label: "Transcripción" },
    { id: "assistant", label: "Asistente" },
  ]);

  protected select(id: string): void {
    this.store.tab.set(id as TabId);
  }
}
