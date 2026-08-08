import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'package:firebase_core/firebase_core.dart';
import 'package:app_links/app_links.dart';
import 'app.dart';
import 'firebase_options.dart';

final deepLinkProvider = StateProvider<Uri?>((ref) => null);

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await dotenv.load();
  try {
    await Firebase.initializeApp(options: DefaultFirebaseOptions.currentPlatform);
  } catch (e) {
    // Already initialized by Google Services plugin, ignore
  }

  final appLinks = AppLinks();
  final container = ProviderContainer();

  Uri? handleLink(Uri uri) {
    if (uri.host == 'reset-password') return uri;
    return null;
  }

  final initialLink = await appLinks.getInitialLink();
  if (initialLink != null) {
    final handled = handleLink(initialLink);
    if (handled != null) {
      container.read(deepLinkProvider.notifier).state = handled;
    }
  }

  appLinks.uriLinkStream.listen((Uri uri) {
    final handled = handleLink(uri);
    if (handled != null) {
      container.read(deepLinkProvider.notifier).state = handled;
    }
  }, onError: (_) {});

  runApp(
    UncontrolledProviderScope(
      container: container,
      child: const VYTAApp(),
    ),
  );
}
