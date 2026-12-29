/* SPDX-License-Identifier: GPL-3.0-only */

'use strict';
'require dom';
'require form';
'require fs';
'require poll';
'require rpc';
'require view';

const callServiceList = rpc.declare({
	object: 'service',
	method: 'list',
	params: ['name'],
	expect: { '': {} }
});

function getServiceStatus() {
	return L.resolveDefault(callServiceList('szudrcom-go'), {}).then(function(res) {
		let isRunning = false;
		try {
			isRunning = Boolean(res['szudrcom-go']['instances']['instance1']['running']);
		} catch (e) { }
		return isRunning;
	});
}

function getRuntimeStatus() {
	return fs.read_direct('/var/run/szudrcom-go/status.json', 'json')
		.then(function(res) {
			return (res && typeof res === 'object') ? res : null;
		})
		.catch(function() {
			return null;
		});
}

function renderStatusNodes(isRunning, st) {
	let nodes = [
		E('div', { style: 'margin-bottom:4px' }, [
			E('em', {}, [
				E('span', { style: 'color:' + (isRunning ? 'green' : 'red') }, [
					E('strong', {}, [
						_('SZU Dr.COM') + ' ' + (isRunning ? _('RUNNING') : _('NOT RUNNING'))
					])
				])
			])
		])
	];

	if (isRunning && st) {
		let parts = [];
		parts.push(E('span', {
			style: 'color:' + (st.online ? 'green' : 'orange') + ';font-weight:bold'
		}, [ st.online ? _('Online') : _('Offline') ]));

		if (st.ip)
			parts.push(E('span', {}, [ ' | IP: ' + st.ip ]));
		if (st.uid)
			parts.push(E('span', {}, [ ' | ' + _('Account') + ': ' + st.uid ]));
		if (st.last_check)
			parts.push(E('span', {}, [ ' | ' + _('Last check') + ': ' + st.last_check ]));
		if (st.message)
			parts.push(E('span', {}, [ ' | ' + st.message ]));

		nodes.push(E('div', { style: 'font-size:90%' }, parts));

		if (st.last_error) {
			nodes.push(E('div', { style: 'font-size:90%;color:#c00;margin-top:2px' }, [
				_('Last error') + ': ' + st.last_error
			]));
		}
	}

	return nodes;
}

return view.extend({
	render() {
		let m, s, o;

		m = new form.Map('szudrcom-go', _('SZU Dr.COM'),
			_('SZU dormitory Dr.COM auto login tool.'));

		s = m.section(form.TypedSection);
		s.anonymous = true;
		s.render = function() {
			poll.add(function() {
				return Promise.all([
					L.resolveDefault(getServiceStatus(), false),
					L.resolveDefault(getRuntimeStatus(), null)
				]).then(function(results) {
					let el = document.getElementById('service_status');
					if (el)
						dom.content(el, renderStatusNodes(results[0], results[1]));
				});
			});

			return E('div', { class: 'cbi-section', id: 'status_bar' }, [
				E('div', { id: 'service_status' }, _('Collecting data...'))
			]);
		};

		s = m.section(form.NamedSection, 'config', 'szudrcom-go', _('Basic Settings'));
		s.tab('general', _('General'));
		s.tab('advanced', _('Advanced'));

		// General tab
		o = s.taboption('general', form.Flag, 'enabled', _('Enable'));
		o.default = o.disabled;
		o.rmempty = false;

		o = s.taboption('general', form.Value, 'username', _('Username'),
			_('Campus card number.'));
		o.rmempty = false;

		o = s.taboption('general', form.Value, 'password', _('Password'));
		o.password = true;
		o.rmempty = false;

		o = s.taboption('general', form.Value, 'portal_host', _('Portal address'));
		o.datatype = 'host';
		o.default = '172.30.255.42';
		o.rmempty = false;

		o = s.taboption('general', form.Value, 'login_port', _('Login port'));
		o.datatype = 'port';
		o.default = '801';
		o.rmempty = false;

		o = s.taboption('general', form.ListValue, 'ip_detect_mode', _('IP detection mode'),
			_('Method to obtain campus IP. Auto is recommended.'));
		o.value('auto', _('Auto (Recommended)'));
		o.value('speedtest', _('SZU Speedtest Page'));
		o.value('chkstatus', _('Dr.COM Status API'));
		o.value('portal', _('Dr.COM Portal Page'));
		o.value('interface', _('Bound Interface'));
		o.value('manual', _('Manual IP'));
		o.default = 'auto';
		o.rmempty = false;

		o = s.taboption('general', form.Value, 'wlan_user_ip', _('Manual IP'));
		o.datatype = 'ip4addr';
		o.depends('ip_detect_mode', 'manual');

		o = s.taboption('general', form.Value, 'duration', _('Check interval'),
			_('Online check interval in seconds.'));
		o.datatype = 'uinteger';
		o.default = '60';
		o.rmempty = false;

		o = s.taboption('general', form.Flag, 'force_login', _('Force periodic login'),
			_('Send login request every interval even if already online.'));
		o.default = o.disabled;
		o.rmempty = false;

		o = s.taboption('general', form.Flag, 'debug', _('Debug mode'),
			_('Output detailed debug information in log.'));
		o.default = o.disabled;
		o.rmempty = false;

		// Advanced tab
		o = s.taboption('advanced', form.Value, 'account_prefix', _('Account prefix'),
			_('Prefix prepended to username, default ",0,".'));
		o.default = ',0,';

		o = s.taboption('advanced', form.Value, 'usertype', _('ISP suffix'),
			_('Optional @suffix appended to username; leave empty normally.'));

		o = s.taboption('advanced', form.Value, 'speedtest_url', _('Speedtest URL'),
			_('SZU page used to detect client IP.'));
		o.default = 'http://www1.szu.edu.cn/nc/speedtest/';

		o = s.taboption('advanced', form.Value, 'wlan_user_mac', _('Client MAC'));
		o.default = '000000000000';

		o = s.taboption('advanced', form.Value, 'timeout', _('Timeout'),
			_('HTTP request timeout in seconds.'));
		o.datatype = 'uinteger';
		o.default = '5';
		o.rmempty = false;

		o = s.taboption('advanced', form.Flag, 'backoff_enable', _('Enable backoff retry'),
			_('Retry with exponential backoff when login fails.'));
		o.default = o.disabled;
		o.rmempty = false;

		o = s.taboption('advanced', form.Value, 'interfaces', _('Bind interface (regex)'),
			_('Interface name or regex (e.g. "wan"). Leave empty for default routing.'));

		o = s.taboption('advanced', form.Value, 'interfaces_interval', _('Multi-interface interval'),
			_('Delay in seconds between interfaces.'));
		o.datatype = 'uinteger';
		o.default = '0';

		o = s.taboption('advanced', form.Value, 'dns_server', _('Custom DNS server'),
			_('Leave empty to use system DNS.'));

		o = s.taboption('advanced', form.Flag, 'enable_https', _('Enable HTTPS'),
			_('Use HTTPS for portal requests.'));
		o.default = o.disabled;
		o.rmempty = false;

		o = s.taboption('advanced', form.Flag, 'skip_cert_verify', _('Skip certificate check'));
		o.default = o.disabled;
		o.depends('enable_https', '1');
		o.rmempty = false;

		return m.render();
	}
});
