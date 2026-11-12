import { Signal } from '@angular/core';
import { Project, ReviewComment, Stroke, User, Version } from './models';

export interface NewComment {
  versionId: string;
  frame: number;
  text: string;
  strokes: Stroke[];
  author: User;
}

export abstract class ReviewApi {
  abstract readonly projects: Signal<Project[]>;
  abstract readonly versions: Signal<Version[]>;
  abstract readonly comments: Signal<ReviewComment[]>;

  abstract addComment(input: NewComment): ReviewComment;
  abstract setResolved(commentId: string, resolved: boolean): void;
  abstract deleteComment(commentId: string): void;
  abstract approveVersion(versionId: string, by: string): void;
  abstract requestChanges(versionId: string, by: string): void;
  abstract resetDemo(): void;
}
