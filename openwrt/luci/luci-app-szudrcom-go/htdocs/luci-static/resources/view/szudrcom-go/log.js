/* SPDX-License-Identifier: GPL-3.0-only */

'use strict';
'require dom';
'require fs';
'require poll';
'require view';

return view.extend({
	render() {
		let css = ' \
			#log_textarea { \
				padding: 10px; \
				text-align: left; \
			} \
			#log_textarea pre { \
				padding: .5rem; \
				word-break: break-all; \
				white-space: pre-wrap; \
				max-height: 65vh; \
				overflow-y: auto; \
				margin: 0; \
			}';

		let log_textarea = E('div', { id: 'log_textarea' },
			E('img', {
				src: L.resource('icons/loading.svg'),
				alt: _('Loading...'),
				style: 'vertical-align:middle'
			}, _('Collecting data...'))
		);

		poll.add(L.bind(function() {
			return fs.read_direct('/var/run/szudrcom-go/szudrcom-go.log', 'text')
				.then(function(res) {
					let pre = E('pre', {}, [
						res.trim() || _('Log is clean.')
					]);
					dom.content(log_textarea, pre);
					pre.scrollTop = pre.scrollHeight;
				}).catch(function(err) {
					let msg;
					if (err.toString().includes('NotFoundError'))
						msg = _('Log file does not exist.');
					else
						msg = _('Unknown error: %s').format(err);

					dom.content(log_textarea, E('pre', {}, [ msg ]));
				});
		}));

		return E([
			E('style', [ css ]),
			E('div', { class: 'cbi-map' }, [
				E('div', { class: 'cbi-section' }, [
					log_textarea,
					E('div', { style: 'text-align:right;margin-top:6px' },
						E('small', {}, _('Refresh every %s seconds.').format(L.env.pollinterval))
					)
				])
			])
		]);
	},

	handleSaveApply: null,
	handleSave: null,
	handleReset: null
});
