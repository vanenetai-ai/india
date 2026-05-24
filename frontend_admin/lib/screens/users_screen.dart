import 'package:flutter/material.dart';

import '../core/api_client.dart';

class UsersScreen extends StatefulWidget {
  const UsersScreen({super.key});
  @override
  State<UsersScreen> createState() => _UsersScreenState();
}

class _UsersScreenState extends State<UsersScreen> {
  final _searchCtl = TextEditingController();
  List _users = [];
  bool _loading = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    try {
      final r = await ApiClient.instance.get('/admin/users', {
        'page': 1,
        'page_size': 50,
        if (_searchCtl.text.trim().isNotEmpty) 'keyword': _searchCtl.text.trim(),
      });
      if (!mounted) return;
      setState(() => _users = (r['users'] as List?) ?? []);
    } catch (_) {}
    if (mounted) setState(() => _loading = false);
  }

  Future<void> _showRelated(String userId, String label) async {
    try {
      final r = await ApiClient.instance.get('/admin/users/$userId/related');
      final list = (r['related'] as List?) ?? [];
      if (!mounted) return;
      showDialog(
        context: context,
        builder: (_) => AlertDialog(
          title: Text('Related accounts of $label'),
          content: SizedBox(
            width: 480,
            child: list.isEmpty
                ? const Text('No suspected related accounts.')
                : ListView(
                    shrinkWrap: true,
                    children: list.map<Widget>((x) {
                      return ListTile(
                        leading: CircleAvatar(
                          child: Text(
                              ((x['confidence'] as num) * 100)
                                  .toStringAsFixed(0)),
                        ),
                        title: Text('${x['phone']}'),
                        subtitle: Text(
                            'Match: ${(x['match_types'] as List).join(", ")}'),
                      );
                    }).toList(),
                  ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(context).pop(),
              child: const Text('Close'),
            ),
          ],
        ),
      );
    } catch (e) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Failed: $e')),
      );
    }
  }

  Future<void> _setPointKill(String uid, bool add) async {
    await ApiClient.instance
        .post('/admin/users/point_kill', {'user_id': uid, 'add': add});
    await _load();
  }

  Future<void> _toggleFreeze(String uid, bool freeze) async {
    await ApiClient.instance
        .post('/admin/users/freeze', {'user_id': uid, 'freeze': freeze});
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.all(12),
          child: Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _searchCtl,
                  decoration: const InputDecoration(
                    border: OutlineInputBorder(),
                    prefixIcon: Icon(Icons.search),
                    labelText: 'Phone / Nickname / Invite Code',
                  ),
                  onSubmitted: (_) => _load(),
                ),
              ),
              const SizedBox(width: 8),
              FilledButton.icon(
                onPressed: _load,
                icon: const Icon(Icons.search),
                label: const Text('Search'),
              ),
            ],
          ),
        ),
        if (_loading) const LinearProgressIndicator(),
        Expanded(
          child: ListView.separated(
            itemCount: _users.length,
            separatorBuilder: (_, __) => const Divider(height: 1),
            itemBuilder: (context, i) {
              final u = _users[i] as Map<String, dynamic>;
              final inKill = u['in_point_kill_list'] == true;
              final frozen = u['frozen'] == true;
              return ListTile(
                leading: CircleAvatar(
                  backgroundColor:
                      frozen ? Colors.red : (inKill ? Colors.orange : null),
                  child: Text((u['nickname'] ?? '?')
                      .toString()
                      .substring(0, 1)
                      .toUpperCase()),
                ),
                title: Text('${u['phone']}  ·  ${u['nickname']}'),
                subtitle: Text(
                  'Balance ₹${u['balance']}  ·  Recharge ₹${u['total_recharge']}  ·  Withdraw ₹${u['total_withdraw']}  ·  Net ₹${u['net_profit']}\n'
                  'Tier ${u['tier']}  ·  Wins ${u['recent_win_count']} / Loses ${u['recent_lose_count']}'
                  '${inKill ? "  · POINT_KILL" : ""}${frozen ? "  · FROZEN" : ""}',
                ),
                isThreeLine: true,
                trailing: PopupMenuButton<String>(
                  onSelected: (v) async {
                    final id = (u['user_id'] ?? u['id']).toString();
                    switch (v) {
                      case 'related':
                        _showRelated(id, u['phone'].toString());
                        break;
                      case 'kill_on':
                        _setPointKill(id, true);
                        break;
                      case 'kill_off':
                        _setPointKill(id, false);
                        break;
                      case 'freeze':
                        _toggleFreeze(id, !frozen);
                        break;
                    }
                  },
                  itemBuilder: (_) => [
                    const PopupMenuItem(
                        value: 'related', child: Text('Related accounts')),
                    PopupMenuItem(
                        value: inKill ? 'kill_off' : 'kill_on',
                        child: Text(inKill
                            ? 'Remove from Point-Kill'
                            : 'Add to Point-Kill')),
                    PopupMenuItem(
                        value: 'freeze',
                        child: Text(frozen ? 'Unfreeze' : 'Freeze')),
                  ],
                ),
              );
            },
          ),
        ),
      ],
    );
  }
}
