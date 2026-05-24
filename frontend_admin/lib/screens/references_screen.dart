import 'package:flutter/material.dart';

import '../core/api_client.dart';

/// 需求参考截图页：从后端 GET /api/v1/photos 拉取列表，
/// 通过 ${API_BASE}/photo/<name> 加载图片，点击可放大查看
class ReferencesScreen extends StatefulWidget {
  const ReferencesScreen({super.key});

  @override
  State<ReferencesScreen> createState() => _ReferencesScreenState();
}

class _ReferencesScreenState extends State<ReferencesScreen> {
  bool _loading = true;
  String? _error;
  List<_PhotoItem> _items = [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final resp = await ApiClient.instance.get('/photos');
      final list = (resp['items'] as List?) ?? const [];
      _items = list
          .map((e) => _PhotoItem(
                name: (e['name'] ?? '').toString(),
                size: (e['size'] ?? 0) as int,
                // url 形如 /photo/foo.jpg，前面拼上 API_BASE 让 nginx 反代到后端
                url: '$kApiBase${e['url']}',
              ))
          .toList();
    } catch (e) {
      _error = e.toString();
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.error_outline, color: Colors.red, size: 36),
            const SizedBox(height: 8),
            Text(_error!, textAlign: TextAlign.center),
            const SizedBox(height: 12),
            FilledButton.icon(
              onPressed: _load,
              icon: const Icon(Icons.refresh),
              label: const Text('Retry'),
            ),
          ],
        ),
      );
    }
    if (_items.isEmpty) {
      return const Center(
        child: Text('No reference photos found.\n请把截图放到项目根目录的 photo/ 下'),
      );
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: LayoutBuilder(builder: (_, c) {
        final cross = c.maxWidth >= 1200
            ? 4
            : c.maxWidth >= 800
                ? 3
                : c.maxWidth >= 500
                    ? 2
                    : 1;
        return GridView.builder(
          padding: const EdgeInsets.all(12),
          gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
            crossAxisCount: cross,
            mainAxisSpacing: 12,
            crossAxisSpacing: 12,
            childAspectRatio: 0.72,
          ),
          itemCount: _items.length,
          itemBuilder: (_, i) => _PhotoCard(
            item: _items[i],
            onTap: () => _openViewer(i),
          ),
        );
      }),
    );
  }

  void _openViewer(int initial) {
    Navigator.of(context).push(MaterialPageRoute(
      builder: (_) => _PhotoViewer(items: _items, initial: initial),
    ));
  }
}

class _PhotoItem {
  final String name;
  final int size;
  final String url;
  const _PhotoItem({required this.name, required this.size, required this.url});
}

class _PhotoCard extends StatelessWidget {
  const _PhotoCard({required this.item, required this.onTap});
  final _PhotoItem item;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Card(
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Expanded(
              child: Hero(
                tag: item.url,
                child: Image.network(
                  item.url,
                  fit: BoxFit.cover,
                  loadingBuilder: (c, child, p) => p == null
                      ? child
                      : const Center(child: CircularProgressIndicator()),
                  errorBuilder: (_, __, ___) => const Center(
                    child: Icon(Icons.broken_image, size: 36),
                  ),
                ),
              ),
            ),
            Padding(
              padding: const EdgeInsets.all(8),
              child: Text(
                item.name,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: const TextStyle(fontSize: 12),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _PhotoViewer extends StatefulWidget {
  const _PhotoViewer({required this.items, required this.initial});
  final List<_PhotoItem> items;
  final int initial;

  @override
  State<_PhotoViewer> createState() => _PhotoViewerState();
}

class _PhotoViewerState extends State<_PhotoViewer> {
  late final PageController _pc = PageController(initialPage: widget.initial);
  late int _idx = widget.initial;

  @override
  Widget build(BuildContext context) {
    final item = widget.items[_idx];
    return Scaffold(
      backgroundColor: Colors.black,
      appBar: AppBar(
        backgroundColor: Colors.black87,
        foregroundColor: Colors.white,
        title: Text('${_idx + 1}/${widget.items.length}  ${item.name}'),
      ),
      body: PageView.builder(
        controller: _pc,
        itemCount: widget.items.length,
        onPageChanged: (i) => setState(() => _idx = i),
        itemBuilder: (_, i) {
          final it = widget.items[i];
          return Center(
            child: Hero(
              tag: it.url,
              child: InteractiveViewer(
                minScale: 0.8,
                maxScale: 5,
                child: Image.network(
                  it.url,
                  fit: BoxFit.contain,
                  errorBuilder: (_, __, ___) => const Icon(
                      Icons.broken_image,
                      color: Colors.white,
                      size: 48),
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}
