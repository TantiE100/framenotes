import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  computed,
  effect,
  inject,
  input,
  viewChild,
} from '@angular/core';
import { RouterLink } from '@angular/router';
import { CurrentUser } from '../../core/current-user';
import { ReviewApi } from '../../core/review-api';
import { ChatService } from '../chat/chat-service';
import { MESSAGES, STATUS_LABELS } from '../../messages';
import { ShortDatePipe } from '../../shared/format';
import { Icon } from '../../shared/icon';
import { CommentPanel } from './comment-panel';
import { ReviewSession } from './review-session';
import { VideoPlayer } from './video-player';

@Component({
  selector: 'fn-review-page',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [RouterLink, VideoPlayer, CommentPanel, Icon, ShortDatePipe],
  providers: [ReviewSession],
  host: { '(document:keydown)': 'onKey($event)' },
  templateUrl: './review-page.html',
  styleUrl: './review-page.scss',
})
export class ReviewPage {
  private readonly api = inject(ReviewApi);
  protected readonly session = inject(ReviewSession);
  protected readonly user = inject(CurrentUser);
  private readonly chat = inject(ChatService);
  private readonly dialog = viewChild<ElementRef<HTMLDialogElement>>('approveDialog');

  readonly projectId = input.required<string>();
  readonly version = input<string>();

  protected readonly statusLabels = STATUS_LABELS;
  protected readonly t = MESSAGES.review;
  protected readonly project = computed(() =>
    this.api.projects().find((p) => p.id === this.projectId()),
  );
  protected readonly versions = computed(() =>
    this.api
      .versions()
      .filter((v) => v.projectId === this.projectId())
      .sort((a, b) => a.number - b.number),
  );
  protected readonly current = computed(() => {
    const versions = this.versions();
    const requested = Number(this.version());
    return versions.find((v) => v.number === requested) ?? versions.at(-1);
  });

  constructor() {
    effect(() => {
      const version = this.current();
      if (version) this.session.load(version);
      this.chat.versionId.set(version?.id ?? null);
    });
    inject(DestroyRef).onDestroy(() => this.chat.versionId.set(null));
  }

  protected openApprove() {
    this.dialog()?.nativeElement.showModal();
  }

  protected confirmApprove() {
    this.session.approve();
    this.dialog()?.nativeElement.close();
  }

  protected onKey(event: KeyboardEvent) {
    const target = event.target as HTMLElement;
    if (target.closest('input, textarea, select, dialog')) return;
    if (event.key === ' ') {
      event.preventDefault();
      this.session.togglePlay();
    } else if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
      event.preventDefault();
      const direction = event.key === 'ArrowLeft' ? -1 : 1;
      this.session.step(direction * (event.shiftKey ? this.session.fps() : 1));
    } else if (event.key === 'Escape') {
      this.session.clearDraft();
    }
  }
}
