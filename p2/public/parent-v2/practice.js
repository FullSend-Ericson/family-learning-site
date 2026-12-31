// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
// @ts-check
/* Practice and homework, a page of its own (before: a tab of the page of progress). */
import { h, html } from './view.js';
import { t } from './text.js';
import { Failure, Loading } from './ui.js';
import { TasksTab } from './homework.js';

/** @param {import('./app.js').PageProps} p */
export function PracticePage({ kid, overview: { o, error }, reload }) {
  return html`<div class="card fill"><h1>${t('重练与作业', 'Practice and homework')}</h1><p class="muted">${t('做没做完按孩子的做题记录自动判断。重练在“知识点分析”或“错题”里安排。', 'Done is judged from the records. Practice is set from the knowledge points or the mistakes.')}</p>
    ${o ? h(TasksTab, { o, kid: kid.id }) : error ? h(Failure, { error, onRetry: reload }) : h(Loading, {})}</div>`;
}
