import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../core/api_client.dart';
import '../core/auth_provider.dart';

class ProfileScreen extends StatefulWidget {
  const ProfileScreen({super.key});

  @override
  State<ProfileScreen> createState() => _ProfileScreenState();
}

class _ProfileScreenState extends State<ProfileScreen> {
  List<dynamic> _bets = [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await ApiClient.instance
          .get('/games/my_bets', {'page': 1, 'page_size': 30});
      if (!mounted) return;
      setState(() => _bets = (r['bets'] as List?) ?? []);
    } catch (_) {}
  }

  @override
  Widget build(BuildContext context) {
    final auth = context.watch<AuthProvider>();
    final p = auth.profile ?? {};
    return Scaffold(
      appBar: AppBar(
        title: const Text('Profile'),
        actions: [
          IconButton(
            tooltip: 'Logout',
            icon: const Icon(Icons.logout),
            onPressed: () => auth.logout(),
          ),
        ],
      ),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text('Phone: ${p['phone'] ?? '-'}'),
                    Text('Nickname: ${p['nickname'] ?? '-'}'),
                    Text('Tier: ${p['tier'] ?? 'normal'}'),
                    Text('Invite Code: ${p['invite_code'] ?? '-'}'),
                    Text('Balance: ₹ ${p['balance'] ?? 0}'),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 16),
            const Text('My Bets',
                style: TextStyle(fontSize: 16, fontWeight: FontWeight.bold)),
            const SizedBox(height: 8),
            ..._bets.map((b) {
              final win = b['status'] == 'win';
              final color = win
                  ? Colors.green
                  : (b['status'] == 'lose' ? Colors.red : Colors.grey);
              return ListTile(
                dense: true,
                leading: Icon(
                    b['kind'] == 'coin_toss' ? Icons.toll : Icons.color_lens,
                    color: color),
                title: Text(
                    '${b['kind']} · ${b['option_str'] ?? ''} · ₹${b['amount']}'),
                subtitle: Text(
                    '${b['issue_no']}  →  ${b['status']}  payout ₹${b['payout']}'),
                trailing: Text(
                  win ? '+${b['payout']}' : '',
                  style: TextStyle(color: color, fontWeight: FontWeight.bold),
                ),
              );
            }),
          ],
        ),
      ),
    );
  }
}
