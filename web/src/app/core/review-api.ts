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
  abstract readonly error: Signal<string | null>;

  abstract load(): Promise<void>;
  abstract addComment(input: NewComment): Promise<ReviewComment | null>;
  abstract setResolved(commentId: string, resolved: boolean): Promise<void>;
  abstract deleteComment(commentId: string): Promise<void>;
  abstract approveVersion(versionId: string, by: string): Promise<void>;
  abstract requestChanges(versionId: string, by: string): Promise<void>;
  abstract resetDemo(): Promise<void>;
}
