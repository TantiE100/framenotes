import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { ReviewApi } from '../../core/review-api';
import { MESSAGES, STATUS_LABELS } from '../../messages';
import { ShortDatePipe } from '../../shared/format';
import { Icon } from '../../shared/icon';

@Component({
  selector: 'fn-projects-page',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [RouterLink, Icon, ShortDatePipe],
  templateUrl: './projects-page.html',
  styleUrl: './projects-page.scss',
})
export class ProjectsPage {
  private readonly api = inject(ReviewApi);
  protected readonly statusLabels = STATUS_LABELS;
  protected readonly t = MESSAGES.projects;

  protected readonly cards = computed(() => {
    const versions = this.api.versions();
    const comments = this.api.comments();
    return this.api.projects().map((project) => {
      const own = versions
        .filter((v) => v.projectId === project.id)
        .sort((a, b) => a.number - b.number);
      const latest = own.at(-1);
      const open = comments.filter((c) => c.versionId === latest?.id && !c.resolved).length;
      return { project, latest, versionCount: own.length, open };
    });
  });

  protected readonly summary = computed(() => {
    const cards = this.cards();
    return {
      inReview: cards.filter((c) => c.latest?.status === 'in_review').length,
      open: cards.reduce((sum, c) => sum + c.open, 0),
      approved: cards.filter((c) => c.latest?.status === 'approved').length,
    };
  });

  protected reset() {
    if (confirm(this.t.resetConfirm)) {
      this.api.resetDemo();
    }
  }
}
