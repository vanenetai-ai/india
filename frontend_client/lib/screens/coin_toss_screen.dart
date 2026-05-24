import 'dart:async';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../core/api_client.dart';
import '../core/auth_provider.dart';

class CoinTossScreen extends StatefulWidget {
  const CoinTossScreen({super.key});

  @override
  State<CoinTossScreen> createState() => _CoinTossScreenState();
}

class _CoinTossScreenState extends State<CoinTossScreen> {
  static const _tiers = [1, 5, 10, 20, 100, 500, 1000];
  int _amount = 10;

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
      final iss = await ApiClient.instance.get('/games/coin_toss/current');
      final his = await ApiClient.instance
          .get('/games/coin_toss/history', {'page': 1, 'page_size': 10});
      if (!mounted) return;
      setState(() {
        _issue = iss;
        _history = (his['results'] as List?) ?? [];
      });
    } catch (_) {}
  }

  Future<void> _bet(String side) async {
    final iss = _issue;
    if (iss == null) return;
    setState(() {
      _busy = true;
      _msg = null;
    });
    try {
      await ApiClient.instance.post('/games/coin_toss/bet', {
        'issue_no': iss['issue_no'],
        'side': side,
        'amount': _amount,
      });
      await context.read<AuthProvider>().refreshProfile();
      setState(() => _msg = 'Bet placed: $side ₹$_amount');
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
        title: const Text('Coin Toss'),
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
                    Text('Closes at: ${iss?['close_at'] ?? '-'}'),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 16),
            const Text('Bet Tiers (Fixed)',
                style: TextStyle(fontWeight: FontWeight.bold)),
            const SizedBox(height: 8),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: _tiers.map((v) {
                final selected = _amount == v;
                return ChoiceChip(
                  label: Text('₹$v'),
                  selected: selected,
                  onSelected: (_) => setState(() => _amount = v),
                );
              }).toList(),
            ),
            const SizedBox(height: 24),
            Row(
              children: [
                Expanded(
                  child: SizedBox(
                    height: 96,
                    child: ElevatedButton(
                      onPressed: _busy ? null : () => _bet('head'),
                      style: ElevatedButton.styleFrom(
                        backgroundColor: const Color(0xFFFFD54F),
                        foregroundColor: Colors.black87,
                      ),
                      child: const Column(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Icon(Icons.face, size: 36),
                          SizedBox(height: 4),
                          Text('HEAD',
                              style: TextStyle(
                                  fontSize: 18, fontWeight: FontWeight.bold)),
                        ],
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: SizedBox(
                    height: 96,
                    child: ElevatedButton(
                      onPressed: _busy ? null : () => _bet('tail'),
                      style: ElevatedButton.styleFrom(
                        backgroundColor: const Color(0xFF90A4AE),
                        foregroundColor: Colors.white,
                      ),
                      child: const Column(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Icon(Icons.album, size: 36),
                          SizedBox(height: 4),
                          Text('TAIL',
                              style: TextStyle(
                                  fontSize: 18, fontWeight: FontWeight.bold)),
                        ],
                      ),
                    ),
                  ),
                ),
              ],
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
                  leading: Icon(
                      r['side'] == 'head' ? Icons.face : Icons.album),
                  title: Text('${r['issue_no']}'),
                  subtitle: Text('Side: ${r['side']}'),
                )),
          ],
        ),
      ),
    );
  }
}
