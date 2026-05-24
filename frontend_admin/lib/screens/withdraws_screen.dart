import 'package:flutter/material.dart';

import '../core/api_client.dart';

class WithdrawsScreen extends StatefulWidget {
  const WithdrawsScreen({super.key});
  @override
  State<WithdrawsScreen> createState() => _WithdrawsScreenState();
}

class _WithdrawsScreenState extends State<WithdrawsScreen> {
  String _status = 'pending';
  List _orders = [];
  bool _loading = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    try {
      final r = await ApiClient.instance.get(
        '/admin/withdraws',
        {'page': 1, 'page_size': 100, 'status': _status},
      );
      if (!mounted) return;
      setState(() => _orders = (r['orders'] as List?) ?? []);
    } catch (_) {}
    if (mounted) setState(() => _loading = false);
  }

  Future<void> _approve(String id, bool approve) async {
    try {
      await ApiClient.instance.post('/admin/withdraws/approve',
          {'order_id': id, 'approve': approve});
      await _load();
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text('Failed: $e')));
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.all(12),
          child: Wrap(
            spacing: 8,
            children: [
              for (final s in const ['pending', 'approved', 'paid', 'rejected'])
                ChoiceChip(
                  label: Text(s),
                  selected: _status == s,
                  onSelected: (_) {
                    setState(() => _status = s);
                    _load();
                  },
                ),
            ],
          ),
        ),
        if (_loading) const LinearProgressIndicator(),
        Expanded(
          child: ListView.separated(
            itemCount: _orders.length,
            separatorBuilder: (_, __) => const Divider(height: 1),
            itemBuilder: (context, i) {
              final o = _orders[i] as Map<String, dynamic>;
              return ListTile(
                leading: const Icon(Icons.payments),
                title: Text(
                    'User ${o['user_id']}  ·  ₹${o['amount']}  ·  ${o['status']}'),
                subtitle: Text('Address: ${o['address']}\nID: ${o['id']}'),
                isThreeLine: true,
                trailing: o['status'] == 'pending'
                    ? Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          IconButton(
                            tooltip: 'Approve',
                            icon: const Icon(Icons.check, color: Colors.green),
                            onPressed: () => _approve(o['id'], true),
                          ),
                          IconButton(
                            tooltip: 'Reject',
                            icon: const Icon(Icons.close, color: Colors.red),
                            onPressed: () => _approve(o['id'], false),
                          ),
                        ],
                      )
                    : null,
              );
            },
          ),
        ),
      ],
    );
  }
}
