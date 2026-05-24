import 'dart:async';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../core/api_client.dart';
import '../core/auth_provider.dart';

class WinGoScreen extends StatefulWidget {
  const WinGoScreen({super.key});

  @override
  State<WinGoScreen> createState() => _WinGoScreenState();
}

class _WinGoScreenState extends State<WinGoScreen> {
  Map<String, dynamic>? _issue;
  List<dynamic> _history = [];
  Timer? _t;
  bool _busy = false;
  String? _msg;

  @override
  void initState() {
    super.initState();
    _refresh();
    _t = Timer.periodic(const Duration(seconds: 5), (_) => _refresh());
  }

  @override
  void dispose() {
    _t?.cancel();
    super.dispose();
  }

  Future<void> _refresh() async {
    try {
      final iss = await ApiClient.instance.get('/games/win_go/current');
      final his = await ApiClient.instance
          .get('/games/win_go/history', {'page': 1, 'page_size': 10});
      if (!mounted) return;
      setState(() {
        _issue = iss;
        _history = (his['results'] as List?) ?? [];
      });
    } catch (_) {}
  }

  Future<void> _bet(String option, {int? number, double amount = 10}) async {
    final iss = _issue;
    if (iss == null) return;
    setState(() {
      _busy = true;
      _msg = null;
    });
    try {
      await ApiClient.instance.post('/games/win_go/bet', {
        'issue_no': iss['issue_no'],
        'option': option,
        'number': number ?? -1,
        'amount': amount,
      });
      await context.read<AuthProvider>().refreshProfile();
      setState(() => _msg = 'Bet placed!');
    } catch (e) {
      setState(() => _msg = e.toString());
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final iss = _issue;
    final auth = context.watch<AuthProvider>();
    final balance = auth.profile?['balance']?.toString() ?? '-';
    return Scaffold(
      appBar: AppBar(
        title: const Text('Win Go'),
        actions: [
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12),
            child: Center(child: Text('₹ $balance')),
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
                  children: [
                    Text('Issue: ${iss?['issue_no'] ?? '-'}',
                        style: const TextStyle(
                            fontSize: 16, fontWeight: FontWeight.bold)),
                    const SizedBox(height: 4),
                    Text('Closes for bet at: ${iss?['close_at'] ?? '-'}'),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 16),
            Row(
              children: [
                Expanded(
                  child: _ColorBtn(
                    label: 'Red',
                    color: const Color(0xFFE53935),
                    onTap: _busy ? null : () => _bet('red'),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: _ColorBtn(
                    label: 'Green',
                    color: const Color(0xFF43A047),
                    onTap: _busy ? null : () => _bet('green'),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Row(
              children: [
                Expanded(
                  child: _ColorBtn(
                    label: 'Big (5-9)',
                    color: const Color(0xFFFB8C00),
                    onTap: _busy ? null : () => _bet('big'),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: _ColorBtn(
                    label: 'Small (0-4)',
                    color: const Color(0xFF1E88E5),
                    onTap: _busy ? null : () => _bet('small'),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            const Text('Pick a number (x9 payout)',
                style: TextStyle(fontWeight: FontWeight.bold)),
            const SizedBox(height: 8),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: List.generate(10, (n) {
                return SizedBox(
                  width: 56,
                  height: 56,
                  child: ElevatedButton(
                    onPressed: _busy ? null : () => _bet('number', number: n),
                    style: ElevatedButton.styleFrom(
                      shape: const CircleBorder(),
                      padding: EdgeInsets.zero,
                    ),
                    child: Text('$n', style: const TextStyle(fontSize: 18)),
                  ),
                );
              }),
            ),
            if (_msg != null) ...[
              const SizedBox(height: 12),
              Text(_msg!, style: const TextStyle(color: Colors.deepOrange)),
            ],
            const SizedBox(height: 24),
            const Text('Recent Results',
                style: TextStyle(fontWeight: FontWeight.bold, fontSize: 16)),
            const SizedBox(height: 8),
            ..._history.map((r) => ListTile(
                  dense: true,
                  leading: CircleAvatar(child: Text('${r['result_number']}')),
                  title: Text('${r['issue_no']}'),
                  subtitle: Text(
                      'Color: ${r['color']}  Size: ${r['size']}'),
                )),
          ],
        ),
      ),
    );
  }
}

class _ColorBtn extends StatelessWidget {
  final String label;
  final Color color;
  final VoidCallback? onTap;
  const _ColorBtn(
      {required this.label, required this.color, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 64,
      child: ElevatedButton(
        onPressed: onTap,
        style: ElevatedButton.styleFrom(
          backgroundColor: color,
          foregroundColor: Colors.white,
        ),
        child: Text(label,
            style:
                const TextStyle(fontSize: 18, fontWeight: FontWeight.bold)),
      ),
    );
  }
}
