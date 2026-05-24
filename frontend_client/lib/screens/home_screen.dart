import 'dart:async';
import 'dart:math' as math;
import 'dart:ui';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';

import '../core/api_client.dart';
import '../core/auth_provider.dart';
import 'coin_toss_screen.dart';
import 'profile_screen.dart';
import 'recharge_screen.dart';
import 'win_go_screen.dart';

// 印度风格调色板（参考国旗与节庆配色）
const _saffron = Color(0xFFFF9933); // 藏红花橙
const _indiaGreen = Color(0xFF138808); // 印度绿
const _gold = Color(0xFFFFC400);
const _deepNavy = Color(0xFF0A1A40);
const _crimson = Color(0xFFC2185B);

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  int _idx = 0;

  late final List<Widget> _pages = const [
    _Lobby(),
    WinGoScreen(),
    CoinTossScreen(),
    RechargeScreen(),
    ProfileScreen(),
  ];

  static const _labels = ['Lobby', 'Win Go', 'Coin Toss', 'Wallet', 'Me'];
  static const _icons = [
    Icons.casino_outlined,
    Icons.color_lens_outlined,
    Icons.toll_outlined,
    Icons.account_balance_wallet_outlined,
    Icons.person_outline,
  ];

  @override
  Widget build(BuildContext context) {
    final isWide = MediaQuery.of(context).size.width >= 800;
    if (isWide) {
      return Scaffold(
        body: Row(
          children: [
            NavigationRail(
              selectedIndex: _idx,
              onDestinationSelected: (i) => setState(() => _idx = i),
              labelType: NavigationRailLabelType.all,
              backgroundColor: _deepNavy,
              selectedIconTheme: const IconThemeData(color: _gold),
              unselectedIconTheme:
                  const IconThemeData(color: Colors.white70),
              selectedLabelTextStyle: const TextStyle(
                  color: _gold, fontWeight: FontWeight.bold),
              unselectedLabelTextStyle:
                  const TextStyle(color: Colors.white70),
              destinations: List.generate(
                _pages.length,
                (i) => NavigationRailDestination(
                  icon: Icon(_icons[i]),
                  label: Text(_labels[i]),
                ),
              ),
            ),
            const VerticalDivider(width: 1),
            Expanded(child: _pages[_idx]),
          ],
        ),
      );
    }
    return Scaffold(
      body: _pages[_idx],
      bottomNavigationBar: NavigationBar(
        selectedIndex: _idx,
        onDestinationSelected: (i) => setState(() => _idx = i),
        destinations: List.generate(
          _pages.length,
          (i) => NavigationDestination(
            icon: Icon(_icons[i]),
            label: _labels[i],
          ),
        ),
      ),
    );
  }
}

// =================== Lobby ===================
class _Lobby extends StatefulWidget {
  const _Lobby();

  @override
  State<_Lobby> createState() => _LobbyState();
}

class _LobbyState extends State<_Lobby> {
  List<String> _photoUrls = const [];

  @override
  void initState() {
    super.initState();
    _loadPhotos();
  }

  Future<void> _loadPhotos() async {
    try {
      final r = await ApiClient.instance.get('/photos');
      final list = (r['items'] as List?) ?? const [];
      if (!mounted) return;
      setState(() {
        _photoUrls = list
            .map<String>((e) => '$kApiBase${e['url']}')
            .toList(growable: false);
      });
    } catch (_) {/* 静默 */}
  }

  @override
  Widget build(BuildContext context) {
    final auth = context.watch<AuthProvider>();
    final p = auth.profile ?? const {};
    final balance = (p['balance'] ?? 0).toString();
    final nickname = (p['nickname'] ?? 'Player').toString();
    final invite = (p['invite_code'] ?? '------').toString();

    return Scaffold(
      backgroundColor: const Color(0xFFFFF7EC),
      body: SafeArea(
        child: CustomScrollView(
          slivers: [
            SliverToBoxAdapter(
              child: _TopBar(
                  nickname: nickname, balance: balance, invite: invite),
            ),
            SliverToBoxAdapter(
              child: _HeroCarousel(photoUrls: _photoUrls),
            ),
            const SliverToBoxAdapter(child: _QuickActions()),
            const SliverToBoxAdapter(child: _SectionTitle('🎯 Featured Games')),
            SliverToBoxAdapter(
              child: _FeaturedGames(photoUrls: _photoUrls),
            ),
            const SliverToBoxAdapter(child: _LiveWinnersTicker()),
            const SliverToBoxAdapter(child: _SectionTitle('🎁 Promotions')),
            const SliverToBoxAdapter(child: _PromoList()),
            SliverToBoxAdapter(child: _ReferBanner(invite: invite)),
            const SliverToBoxAdapter(child: _TrustStrip()),
            const SliverToBoxAdapter(child: SizedBox(height: 24)),
          ],
        ),
      ),
    );
  }
}

// =================== 顶部用户条 ===================
class _TopBar extends StatelessWidget {
  const _TopBar(
      {required this.nickname, required this.balance, required this.invite});
  final String nickname;
  final String balance;
  final String invite;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: const BoxDecoration(
        gradient: LinearGradient(
          colors: [_saffron, _crimson],
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
        ),
      ),
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 18),
      child: Row(
        children: [
          CircleAvatar(
            radius: 22,
            backgroundColor: Colors.white,
            child: Text(
              nickname.substring(0, 1).toUpperCase(),
              style: const TextStyle(
                  color: _crimson, fontWeight: FontWeight.bold),
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Namaste, $nickname 🙏',
                  style: const TextStyle(
                      color: Colors.white,
                      fontSize: 15,
                      fontWeight: FontWeight.bold),
                ),
                const SizedBox(height: 2),
                Row(
                  children: [
                    const Icon(Icons.card_giftcard,
                        color: Colors.white70, size: 14),
                    const SizedBox(width: 4),
                    Text('Invite: $invite',
                        style: const TextStyle(
                            color: Colors.white70, fontSize: 12)),
                    const SizedBox(width: 4),
                    InkWell(
                      onTap: () {
                        Clipboard.setData(ClipboardData(text: invite));
                        ScaffoldMessenger.of(context).showSnackBar(
                          const SnackBar(
                              duration: Duration(seconds: 1),
                              content: Text('Invite code copied')),
                        );
                      },
                      child: const Icon(Icons.copy,
                          color: Colors.white70, size: 14),
                    ),
                  ],
                ),
              ],
            ),
          ),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
            decoration: BoxDecoration(
              color: Colors.white,
              borderRadius: BorderRadius.circular(14),
              boxShadow: const [
                BoxShadow(color: Colors.black26, blurRadius: 6, offset: Offset(0, 2))
              ],
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                const Text('Balance',
                    style: TextStyle(fontSize: 11, color: Colors.black54)),
                Text('₹ $balance',
                    style: const TextStyle(
                        fontSize: 18,
                        fontWeight: FontWeight.bold,
                        color: _crimson)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

// =================== 英雄轮播 ===================
class _HeroCarousel extends StatefulWidget {
  const _HeroCarousel({required this.photoUrls});
  final List<String> photoUrls;

  @override
  State<_HeroCarousel> createState() => _HeroCarouselState();
}

class _HeroCarouselState extends State<_HeroCarousel> {
  final _pc = PageController(viewportFraction: 0.92);
  Timer? _timer;
  int _idx = 0;

  static const _slides = [
    _Slide(
      tag: 'WELCOME BONUS',
      title: '100% Bonus on First Deposit',
      subtitle: 'Add ₹500 → Play with ₹1,000. Pay-Day every day.',
      cta: 'Recharge Now',
      colors: [_saffron, _crimson],
      icon: Icons.local_fire_department,
    ),
    _Slide(
      tag: 'REFER & EARN',
      title: 'Bring a Friend, Get ₹500',
      subtitle: 'Share your invite code – earn lifetime commission.',
      cta: 'Invite Now',
      colors: [_indiaGreen, Color(0xFF1E5F1E)],
      icon: Icons.handshake,
    ),
    _Slide(
      tag: 'DAILY CHECK-IN',
      title: 'Login 7 Days, Win ₹777',
      subtitle: 'Claim your daily reward in the Wallet tab.',
      cta: 'Claim',
      colors: [_deepNavy, Color(0xFF1A2C5C)],
      icon: Icons.calendar_today,
    ),
    _Slide(
      tag: 'INSTANT PAYOUT',
      title: 'Withdraw to UPI in 5 minutes',
      subtitle: 'PhonePe • Paytm • Google Pay supported.',
      cta: 'Learn More',
      colors: [_crimson, _saffron],
      icon: Icons.bolt,
    ),
  ];

  @override
  void initState() {
    super.initState();
    _timer = Timer.periodic(const Duration(seconds: 4), (_) {
      if (!mounted || !_pc.hasClients) return;
      _idx = (_idx + 1) % _slides.length;
      _pc.animateToPage(_idx,
          duration: const Duration(milliseconds: 480),
          curve: Curves.easeInOut);
    });
  }

  @override
  void dispose() {
    _timer?.cancel();
    _pc.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        const SizedBox(height: 14),
        SizedBox(
          height: 170,
          child: PageView.builder(
            controller: _pc,
            itemCount: _slides.length,
            onPageChanged: (i) => setState(() => _idx = i),
            itemBuilder: (_, i) {
              final s = _slides[i];
              final bg = widget.photoUrls.isEmpty
                  ? null
                  : widget.photoUrls[i % widget.photoUrls.length];
              return _HeroCard(slide: s, bgUrl: bg);
            },
          ),
        ),
        const SizedBox(height: 8),
        Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: List.generate(_slides.length, (i) {
            final active = i == _idx;
            return AnimatedContainer(
              duration: const Duration(milliseconds: 220),
              margin: const EdgeInsets.symmetric(horizontal: 3),
              width: active ? 18 : 6,
              height: 6,
              decoration: BoxDecoration(
                color: active ? _crimson : Colors.black26,
                borderRadius: BorderRadius.circular(3),
              ),
            );
          }),
        ),
      ],
    );
  }
}

class _Slide {
  final String tag, title, subtitle, cta;
  final List<Color> colors;
  final IconData icon;
  const _Slide({
    required this.tag,
    required this.title,
    required this.subtitle,
    required this.cta,
    required this.colors,
    required this.icon,
  });
}

class _HeroCard extends StatelessWidget {
  const _HeroCard({required this.slide, required this.bgUrl});
  final _Slide slide;
  final String? bgUrl;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 6),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(20),
        child: Stack(
          fit: StackFit.expand,
          children: [
            // 渐变底色
            Container(
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  colors: slide.colors,
                  begin: Alignment.topLeft,
                  end: Alignment.bottomRight,
                ),
              ),
            ),
            // 模糊照片纹理
            if (bgUrl != null)
              Opacity(
                opacity: 0.18,
                child: ImageFiltered(
                  imageFilter: ImageFilter.blur(sigmaX: 12, sigmaY: 12),
                  child: Image.network(bgUrl!,
                      fit: BoxFit.cover,
                      errorBuilder: (_, __, ___) => const SizedBox()),
                ),
              ),
            // 装饰 - 大圆环
            Positioned(
              right: -40,
              top: -40,
              child: Container(
                width: 160,
                height: 160,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  border:
                      Border.all(color: Colors.white.withOpacity(0.25), width: 2),
                ),
              ),
            ),
            Positioned(
              right: 24,
              bottom: 18,
              child: Icon(slide.icon, size: 70, color: Colors.white24),
            ),
            // 文案
            Padding(
              padding: const EdgeInsets.all(18),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Container(
                    padding: const EdgeInsets.symmetric(
                        horizontal: 10, vertical: 4),
                    decoration: BoxDecoration(
                      color: Colors.white24,
                      borderRadius: BorderRadius.circular(12),
                      border: Border.all(color: Colors.white54),
                    ),
                    child: Text(slide.tag,
                        style: const TextStyle(
                            color: Colors.white,
                            fontSize: 11,
                            fontWeight: FontWeight.bold,
                            letterSpacing: 1.2)),
                  ),
                  Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(slide.title,
                          style: const TextStyle(
                              color: Colors.white,
                              fontSize: 19,
                              fontWeight: FontWeight.bold,
                              shadows: [
                                Shadow(blurRadius: 4, color: Colors.black54)
                              ])),
                      const SizedBox(height: 4),
                      Text(slide.subtitle,
                          style: const TextStyle(
                              color: Colors.white, fontSize: 12)),
                    ],
                  ),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                          horizontal: 14, vertical: 6),
                      decoration: BoxDecoration(
                        color: _gold,
                        borderRadius: BorderRadius.circular(20),
                      ),
                      child: Text(slide.cta,
                          style: const TextStyle(
                              color: _deepNavy,
                              fontWeight: FontWeight.bold,
                              fontSize: 12)),
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

// =================== 快捷动作 ===================
class _QuickActions extends StatelessWidget {
  const _QuickActions();

  @override
  Widget build(BuildContext context) {
    final items = const [
      _Quick(icon: Icons.add_circle, label: 'Recharge', color: _indiaGreen),
      _Quick(icon: Icons.account_balance, label: 'Withdraw', color: _crimson),
      _Quick(icon: Icons.share, label: 'Refer', color: _saffron),
      _Quick(icon: Icons.support_agent, label: 'Support', color: _deepNavy),
    ];
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 18, 16, 6),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.spaceBetween,
        children: items.map((q) => Expanded(child: q)).toList(),
      ),
    );
  }
}

class _Quick extends StatelessWidget {
  final IconData icon;
  final String label;
  final Color color;
  const _Quick(
      {required this.icon, required this.label, required this.color});

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Container(
          width: 46,
          height: 46,
          decoration: BoxDecoration(
            color: color.withOpacity(0.12),
            shape: BoxShape.circle,
            border: Border.all(color: color.withOpacity(0.4)),
          ),
          child: Icon(icon, color: color),
        ),
        const SizedBox(height: 4),
        Text(label,
            style: const TextStyle(fontSize: 11, fontWeight: FontWeight.w600)),
      ],
    );
  }
}

// =================== Section 标题 ===================
class _SectionTitle extends StatelessWidget {
  const _SectionTitle(this.text);
  final String text;
  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 18, 16, 8),
      child: Row(
        children: [
          Text(text,
              style: const TextStyle(
                  fontSize: 17, fontWeight: FontWeight.bold)),
          const Spacer(),
        ],
      ),
    );
  }
}

// =================== 游戏卡 ===================
class _FeaturedGames extends StatelessWidget {
  const _FeaturedGames({required this.photoUrls});
  final List<String> photoUrls;

  @override
  Widget build(BuildContext context) {
    String? pickBg(int i) =>
        photoUrls.isEmpty ? null : photoUrls[i % photoUrls.length];

    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      child: Column(
        children: [
          Row(
            children: [
              Expanded(
                child: _GameCard(
                  title: 'Win Go',
                  hindi: 'विन गो',
                  subtitle: 'Red • Green • Big • Small',
                  payout: 'Up to ×9',
                  gradient: const [_crimson, _saffron],
                  bgUrl: pickBg(2),
                  onTap: () => _go(context, const WinGoScreen()),
                  artwork: const _WinGoArtwork(),
                ),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: _GameCard(
                  title: 'Coin Toss',
                  hindi: 'सिक्का टॉस',
                  subtitle: 'Head or Tail',
                  payout: '×1.95',
                  gradient: const [_deepNavy, Color(0xFF2A4187)],
                  bgUrl: pickBg(5),
                  onTap: () => _go(context, const CoinTossScreen()),
                  artwork: const _CoinArtwork(),
                ),
              ),
            ],
          ),
          const SizedBox(height: 10),
          _GameCard(
            title: 'Andar Bahar',
            hindi: 'अंदर बाहर',
            subtitle: 'India\'s favourite – coming soon 🔒',
            payout: '×1.9',
            gradient: const [Color(0xFF6A1B9A), Color(0xFFB388FF)],
            bgUrl: pickBg(7),
            onTap: () {
              ScaffoldMessenger.of(context).showSnackBar(
                const SnackBar(
                    duration: Duration(seconds: 1),
                    content: Text('Coming soon — stay tuned!')),
              );
            },
            artwork: const _AndarBaharArtwork(),
            tall: false,
            wide: true,
          ),
        ],
      ),
    );
  }

  void _go(BuildContext c, Widget w) {
    Navigator.of(c).push(MaterialPageRoute(builder: (_) => w));
  }
}

class _GameCard extends StatelessWidget {
  final String title, hindi, subtitle, payout;
  final List<Color> gradient;
  final String? bgUrl;
  final VoidCallback onTap;
  final Widget artwork;
  final bool tall;
  final bool wide;
  const _GameCard({
    required this.title,
    required this.hindi,
    required this.subtitle,
    required this.payout,
    required this.gradient,
    required this.bgUrl,
    required this.onTap,
    required this.artwork,
    this.tall = true,
    this.wide = false,
  });

  @override
  Widget build(BuildContext context) {
    final h = wide ? 110.0 : (tall ? 170.0 : 140.0);
    return Material(
      color: Colors.transparent,
      child: InkWell(
        borderRadius: BorderRadius.circular(18),
        onTap: onTap,
        child: ClipRRect(
          borderRadius: BorderRadius.circular(18),
          child: SizedBox(
            height: h,
            child: Stack(
              fit: StackFit.expand,
              children: [
                Container(
                  decoration: BoxDecoration(
                    gradient: LinearGradient(
                      colors: gradient,
                      begin: Alignment.topLeft,
                      end: Alignment.bottomRight,
                    ),
                  ),
                ),
                if (bgUrl != null)
                  Opacity(
                    opacity: 0.15,
                    child: ImageFiltered(
                      imageFilter: ImageFilter.blur(sigmaX: 14, sigmaY: 14),
                      child: Image.network(bgUrl!,
                          fit: BoxFit.cover,
                          errorBuilder: (_, __, ___) => const SizedBox()),
                    ),
                  ),
                Positioned(
                    right: -10, bottom: -10, top: -10, child: artwork),
                Padding(
                  padding: const EdgeInsets.all(14),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisAlignment: MainAxisAlignment.spaceBetween,
                    children: [
                      Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(title,
                              style: const TextStyle(
                                  color: Colors.white,
                                  fontSize: 18,
                                  fontWeight: FontWeight.bold,
                                  shadows: [
                                    Shadow(blurRadius: 3, color: Colors.black54)
                                  ])),
                          Text(hindi,
                              style: TextStyle(
                                  color: Colors.white.withOpacity(0.85),
                                  fontSize: 13)),
                        ],
                      ),
                      Row(
                        children: [
                          Container(
                            padding: const EdgeInsets.symmetric(
                                horizontal: 8, vertical: 3),
                            decoration: BoxDecoration(
                              color: _gold,
                              borderRadius: BorderRadius.circular(8),
                            ),
                            child: Text(payout,
                                style: const TextStyle(
                                    color: _deepNavy,
                                    fontSize: 11,
                                    fontWeight: FontWeight.bold)),
                          ),
                          const SizedBox(width: 6),
                          Expanded(
                            child: Text(subtitle,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                style: const TextStyle(
                                    color: Colors.white, fontSize: 11)),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

// 简单 Canvas 绘图作为游戏图标 -----------------------------------------
class _WinGoArtwork extends StatelessWidget {
  const _WinGoArtwork();
  @override
  Widget build(BuildContext context) {
    return CustomPaint(
        painter: _WinGoPainter(), child: const SizedBox.expand());
  }
}

class _WinGoPainter extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    final r = size.shortestSide * 0.32;
    final cx = size.width - r - 6;
    final cy = size.height / 2;
    void orb(Color c, Offset o) {
      canvas.drawCircle(
          Offset(cx + o.dx, cy + o.dy),
          r * 0.55,
          Paint()
            ..shader = RadialGradient(colors: [c, c.withOpacity(0.0)])
                .createShader(Rect.fromCircle(
                    center: Offset(cx + o.dx, cy + o.dy), radius: r * 0.55)));
    }

    orb(Colors.redAccent, const Offset(0, -18));
    orb(Colors.greenAccent, const Offset(20, 22));
    orb(Colors.amber, const Offset(-26, 20));
  }

  @override
  bool shouldRepaint(covariant CustomPainter oldDelegate) => false;
}

class _CoinArtwork extends StatelessWidget {
  const _CoinArtwork();
  @override
  Widget build(BuildContext context) {
    return CustomPaint(
        painter: _CoinPainter(), child: const SizedBox.expand());
  }
}

class _CoinPainter extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    final r = size.shortestSide * 0.34;
    final c = Offset(size.width - r - 8, size.height / 2);
    final outer = Paint()
      ..shader = const LinearGradient(
              colors: [Color(0xFFFFD700), Color(0xFFB8860B)])
          .createShader(Rect.fromCircle(center: c, radius: r));
    canvas.drawCircle(c, r, outer);
    canvas.drawCircle(c, r * 0.78, Paint()..color = Colors.white12);
    final tp = TextPainter(
      text: const TextSpan(
        text: '₹',
        style: TextStyle(
            color: Colors.white,
            fontWeight: FontWeight.bold,
            fontSize: 28,
            shadows: [Shadow(blurRadius: 3, color: Colors.black45)]),
      ),
      textDirection: TextDirection.ltr,
    )..layout();
    tp.paint(canvas, c - Offset(tp.width / 2, tp.height / 2));
  }

  @override
  bool shouldRepaint(covariant CustomPainter oldDelegate) => false;
}

class _AndarBaharArtwork extends StatelessWidget {
  const _AndarBaharArtwork();
  @override
  Widget build(BuildContext context) {
    return CustomPaint(
        painter: _CardsPainter(), child: const SizedBox.expand());
  }
}

class _CardsPainter extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    void card(Offset o, double rotate, Color c) {
      canvas.save();
      canvas.translate(size.width - 70 + o.dx, size.height / 2 + o.dy);
      canvas.rotate(rotate);
      final r = RRect.fromRectAndRadius(
          const Rect.fromLTWH(-22, -32, 44, 64), const Radius.circular(6));
      canvas.drawRRect(r, Paint()..color = Colors.white);
      canvas.drawRRect(
          r,
          Paint()
            ..color = c
            ..style = PaintingStyle.stroke
            ..strokeWidth = 2);
      final tp = TextPainter(
        text: TextSpan(
            text: '♠',
            style: TextStyle(
                color: c, fontSize: 22, fontWeight: FontWeight.bold)),
        textDirection: TextDirection.ltr,
      )..layout();
      tp.paint(canvas, Offset(-tp.width / 2, -tp.height / 2));
      canvas.restore();
    }

    card(const Offset(-14, -2), -0.18, _crimson);
    card(const Offset(18, 4), 0.16, _deepNavy);
  }

  @override
  bool shouldRepaint(covariant CustomPainter oldDelegate) => false;
}

// =================== 实时中奖滚动 ===================
class _LiveWinnersTicker extends StatefulWidget {
  const _LiveWinnersTicker();
  @override
  State<_LiveWinnersTicker> createState() => _LiveWinnersTickerState();
}

class _LiveWinnersTickerState extends State<_LiveWinnersTicker>
    with SingleTickerProviderStateMixin {
  late final ScrollController _sc = ScrollController();
  Timer? _t;
  final _rng = math.Random();

  static const _names = [
    'Aarav', 'Vihaan', 'Aditya', 'Arjun', 'Reyansh', 'Krishna', 'Ishaan',
    'Saanvi', 'Aanya', 'Aadhya', 'Diya', 'Pari', 'Anaya', 'Myra', 'Ananya',
    'Rahul', 'Rohan', 'Karan', 'Riya', 'Priya'
  ];

  @override
  void initState() {
    super.initState();
    _t = Timer.periodic(const Duration(milliseconds: 40), (_) {
      if (!_sc.hasClients) return;
      final next = _sc.offset + 1.2;
      if (next >= _sc.position.maxScrollExtent) {
        _sc.jumpTo(0);
      } else {
        _sc.jumpTo(next);
      }
    });
  }

  @override
  void dispose() {
    _t?.cancel();
    _sc.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final entries = List.generate(40, (i) {
      final name = _names[(_rng.nextInt(_names.length))];
      final amt = (50 + _rng.nextInt(950)) * 10;
      final game = _rng.nextBool() ? 'Win Go' : 'Coin Toss';
      return _WinChip(name: name, amount: amt, game: game);
    });
    return Container(
      margin: const EdgeInsets.fromLTRB(12, 16, 12, 0),
      padding: const EdgeInsets.symmetric(vertical: 10),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(14),
        boxShadow: const [
          BoxShadow(color: Colors.black12, blurRadius: 6, offset: Offset(0, 2))
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Padding(
            padding: EdgeInsets.fromLTRB(14, 0, 14, 6),
            child: Row(
              children: [
                Icon(Icons.bolt, color: _crimson, size: 16),
                SizedBox(width: 4),
                Text('Live Winners',
                    style: TextStyle(fontWeight: FontWeight.bold)),
              ],
            ),
          ),
          SizedBox(
            height: 36,
            child: ListView(
              controller: _sc,
              scrollDirection: Axis.horizontal,
              physics: const NeverScrollableScrollPhysics(),
              padding: const EdgeInsets.symmetric(horizontal: 10),
              children: entries,
            ),
          ),
        ],
      ),
    );
  }
}

class _WinChip extends StatelessWidget {
  final String name;
  final int amount;
  final String game;
  const _WinChip(
      {required this.name, required this.amount, required this.game});

  @override
  Widget build(BuildContext context) {
    final masked = name.length <= 2
        ? name
        : '${name.substring(0, 2)}${'*' * (name.length - 2)}';
    return Container(
      margin: const EdgeInsets.symmetric(horizontal: 4),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      decoration: BoxDecoration(
        color: _indiaGreen.withOpacity(0.08),
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: _indiaGreen.withOpacity(0.3)),
      ),
      child: Row(
        children: [
          const Icon(Icons.emoji_events, color: _gold, size: 14),
          const SizedBox(width: 4),
          Text('$masked won ',
              style: const TextStyle(fontSize: 12)),
          Text('₹$amount',
              style: const TextStyle(
                  fontSize: 12,
                  color: _indiaGreen,
                  fontWeight: FontWeight.bold)),
          Text('  •  $game',
              style: const TextStyle(
                  fontSize: 11, color: Colors.black54)),
        ],
      ),
    );
  }
}

// =================== 活动列表 ===================
class _PromoList extends StatelessWidget {
  const _PromoList();

  @override
  Widget build(BuildContext context) {
    final promos = const [
      _Promo('First Recharge Bonus', 'Get 100% extra on your first deposit',
          Icons.savings, _saffron),
      _Promo('Refer & Earn 30% Lifetime',
          'Permanent commission from every friend you bring',
          Icons.diversity_3, _indiaGreen),
      _Promo('VIP Cashback up to 10%',
          'Climb tiers, unlock weekly rebates and gifts',
          Icons.workspace_premium, _crimson),
      _Promo('Festival Mega Draw',
          'Diwali ₹5,00,000 prize pool every weekend',
          Icons.celebration, _deepNavy),
    ];
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      child: Column(
        children: promos.map((p) => _PromoTile(p: p)).toList(),
      ),
    );
  }
}

class _Promo {
  final String title, desc;
  final IconData icon;
  final Color color;
  const _Promo(this.title, this.desc, this.icon, this.color);
}

class _PromoTile extends StatelessWidget {
  const _PromoTile({required this.p});
  final _Promo p;

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.symmetric(vertical: 5),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: Colors.black12),
      ),
      child: Row(
        children: [
          Container(
            width: 44,
            height: 44,
            decoration: BoxDecoration(
              color: p.color.withOpacity(0.12),
              borderRadius: BorderRadius.circular(12),
            ),
            child: Icon(p.icon, color: p.color),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(p.title,
                    style: const TextStyle(
                        fontWeight: FontWeight.bold, fontSize: 14)),
                const SizedBox(height: 2),
                Text(p.desc,
                    style: const TextStyle(
                        color: Colors.black54, fontSize: 12)),
              ],
            ),
          ),
          const Icon(Icons.chevron_right, color: Colors.black38),
        ],
      ),
    );
  }
}

// =================== 邀请横条 ===================
class _ReferBanner extends StatelessWidget {
  const _ReferBanner({required this.invite});
  final String invite;
  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.fromLTRB(12, 14, 12, 0),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        gradient: const LinearGradient(
          colors: [_indiaGreen, Color(0xFF1E5F1E)],
          begin: Alignment.centerLeft,
          end: Alignment.centerRight,
        ),
        borderRadius: BorderRadius.circular(18),
      ),
      child: Row(
        children: [
          const Icon(Icons.diversity_3, color: _gold, size: 36),
          const SizedBox(width: 12),
          const Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('Refer Friends · Earn ₹500',
                    style: TextStyle(
                        color: Colors.white,
                        fontSize: 15,
                        fontWeight: FontWeight.bold)),
                Text(
                    'Plus get 30% lifetime commission from every recharge they make.',
                    style: TextStyle(color: Colors.white70, fontSize: 11)),
              ],
            ),
          ),
          ElevatedButton(
            style: ElevatedButton.styleFrom(
                backgroundColor: _gold,
                foregroundColor: _deepNavy,
                shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(20))),
            onPressed: () {
              Clipboard.setData(ClipboardData(text: invite));
              ScaffoldMessenger.of(context).showSnackBar(
                SnackBar(
                    duration: const Duration(seconds: 1),
                    content: Text('Invite code $invite copied')),
              );
            },
            child: const Text('Share'),
          ),
        ],
      ),
    );
  }
}

// =================== 信任条 ===================
class _TrustStrip extends StatelessWidget {
  const _TrustStrip();
  @override
  Widget build(BuildContext context) {
    final items = const [
      _Trust(Icons.verified_user, '100% Secure', 'SSL & RNG certified'),
      _Trust(Icons.bolt, 'Instant Payout', 'UPI in 5 minutes'),
      _Trust(Icons.support_agent, '24×7 Support', 'WhatsApp & Live chat'),
    ];
    return Container(
      margin: const EdgeInsets.fromLTRB(12, 16, 12, 0),
      padding: const EdgeInsets.symmetric(vertical: 14, horizontal: 8),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: Colors.black12),
      ),
      child: Row(
        children: items.map((i) => Expanded(child: i)).toList(),
      ),
    );
  }
}

class _Trust extends StatelessWidget {
  final IconData icon;
  final String title, desc;
  const _Trust(this.icon, this.title, this.desc);

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Icon(icon, color: _crimson, size: 22),
        const SizedBox(height: 4),
        Text(title,
            style: const TextStyle(
                fontSize: 12, fontWeight: FontWeight.bold)),
        Text(desc,
            style: const TextStyle(fontSize: 10, color: Colors.black54),
            textAlign: TextAlign.center),
      ],
    );
  }
}
