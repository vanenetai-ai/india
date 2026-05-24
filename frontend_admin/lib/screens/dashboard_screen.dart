import 'dart:async';
import 'package:flutter/material.dart';

import '../core/api_client.dart';

class DashboardScreen extends StatefulWidget {
  const DashboardScreen({super.key});
  @override
  State<DashboardScreen> createState() => _DashboardScreenState();
}

class _DashboardScreenState extends State<DashboardScreen> {
  Map<String, dynamic>? _stats;
  Timer? _t;

  @override
  void initState() {
    super.initState();
    _refresh();
    _t = Timer.periodic(const Duration(seconds: 10), (_) => _refresh());
  }

  @override
  void dispose() {
    _t?.cancel();
    super.dispose();
  }

  Future<void> _refresh() async {
    try {
      final r = await ApiClient.instance.get('/admin/dashboard');
      if (!mounted) return;
      setState(() => _stats = r as Map<String, dynamic>);
    } catch (_) {}
  }

  Widget _kpi(String label, String value, {Color? color}) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(label,
                style: const TextStyle(fontSize: 12, color: Colors.grey)),
            const SizedBox(height: 4),
            Text(value,
                style: TextStyle(
                    fontSize: 22,
                    fontWeight: FontWeight.bold,
                    color: color)),
          ],
        ),
      ),
    );
  }

  String f(num? v) =>
      v == null ? '-' : v.toStringAsFixed(v is double ? 2 : 0);

  @override
  Widget build(BuildContext context) {
    final s = _stats;
    final wide = MediaQuery.of(context).size.width >= 900;
    final cross = wide ? 4 : 2;
    return RefreshIndicator(
      onRefresh: _refresh,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (s == null)
            const Padding(
              padding: EdgeInsets.all(24),
              child: Center(child: CircularProgressIndicator()),
            )
          else ...[
            if (s['circuit_breaker_active'] == true)
              Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: Colors.red.withOpacity(0.1),
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: Colors.red),
                ),
                child: const Row(
                  children: [
                    Icon(Icons.warning, color: Colors.red),
                    SizedBox(width: 8),
                    Expanded(
                      child: Text(
                        'Circuit Breaker ACTIVE — platform is in lock-down mode.',
                        style: TextStyle(
                            color: Colors.red, fontWeight: FontWeight.bold),
                      ),
                    )
                  ],
                ),
              ),
            const SizedBox(height: 12),
            GridView.count(
              crossAxisCount: cross,
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              mainAxisSpacing: 12,
              crossAxisSpacing: 12,
              childAspectRatio: 1.6,
              children: [
                _kpi('Today Recharge', '₹ ${f(s['today_recharge'])}',
                    color: Colors.green),
                _kpi('Today Withdraw', '₹ ${f(s['today_withdraw'])}',
                    color: Colors.orange),
                _kpi('Today Bet', '₹ ${f(s['today_bet_amount'])}'),
                _kpi('Today Payout', '₹ ${f(s['today_payout'])}'),
                _kpi('Net Profit', '₹ ${f(s['today_net_profit'])}',
                    color: Colors.blue),
                _kpi('Active Users', '${s['active_users'] ?? 0}'),
                _kpi('New Users', '${s['new_users'] ?? 0}'),
                _kpi(
                  'Circuit Breaker',
                  s['circuit_breaker_active'] == true ? 'ON' : 'off',
                  color: s['circuit_breaker_active'] == true
                      ? Colors.red
                      : Colors.green,
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}
