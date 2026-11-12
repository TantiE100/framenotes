import { Pipe, PipeTransform } from '@angular/core';
import { LOCALE } from '../messages';

const dateTimeFormat = new Intl.DateTimeFormat(LOCALE, {
  day: 'numeric',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
});

const dayFormat = new Intl.DateTimeFormat(LOCALE, { day: 'numeric', month: 'short' });

export function initials(name: string) {
  return name
    .split(' ')
    .slice(0, 2)
    .map((part) => part[0])
    .join('');
}

@Pipe({ name: 'shortDate' })
export class ShortDatePipe implements PipeTransform {
  transform(iso: string, precision: 'minute' | 'day' = 'minute'): string {
    return (precision === 'day' ? dayFormat : dateTimeFormat).format(new Date(iso));
  }
}
