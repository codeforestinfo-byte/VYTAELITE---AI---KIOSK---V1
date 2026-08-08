import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'config/theme.dart';
import 'providers/auth_provider.dart';
import 'main.dart' show deepLinkProvider;
import 'screens/splash/splash_screen.dart';
import 'screens/auth/login_screen.dart';
import 'screens/auth/register_screen.dart';
import 'screens/auth/email_verification_screen.dart';
import 'screens/auth/reset_password_screen.dart';
import 'screens/auth/forgot_password_screen.dart';
import 'screens/auth/verify_otp_screen.dart';
import 'screens/auth/reset_password_phone_screen.dart';
import 'screens/onboarding/onboarding_carousel.dart';
import 'screens/onboarding/onboarding_page.dart';
import 'screens/home/home_screen.dart';
import 'screens/qr/qr_display_screen.dart';
import 'screens/pin/set_pin_screen.dart';
import 'screens/recommendations/history_screen.dart';
import 'screens/recommendations/session_detail_screen.dart';
import 'screens/profile/edit_profile_screen.dart';
import 'screens/profile/settings_screen.dart';
import 'screens/help/help_screen.dart';

final routerProvider = Provider<GoRouter>((ref) {
  final authState = ref.watch(authProvider);

  return GoRouter(
    initialLocation: '/splash',
    redirect: (context, state) {
      final isLoggedIn = authState.status == AuthStatus.authenticated;
      final isAuthRoute = state.matchedLocation == '/login' ||
          state.matchedLocation == '/register' ||
          state.matchedLocation == '/onboarding-carousel' ||
          state.matchedLocation == '/forgot-password' ||
          state.matchedLocation.startsWith('/reset-password') ||
          state.matchedLocation.startsWith('/verify-otp');

      if (state.matchedLocation == '/splash') return null;

      if (!isLoggedIn && !isAuthRoute) return '/login';
      if (isLoggedIn && isAuthRoute && !state.matchedLocation.startsWith('/reset-password')) return '/onboarding';

      return null;
    },
    routes: [
      GoRoute(path: '/splash', builder: (_, __) => const SplashScreen()),
      GoRoute(path: '/login', builder: (_, __) => const LoginScreen()),
      GoRoute(path: '/register', builder: (_, __) => const RegisterScreen()),
      GoRoute(path: '/forgot-password', builder: (_, __) => const ForgotPasswordScreen()),
      GoRoute(path: '/email-verification', builder: (_, __) => const EmailVerificationScreen()),
      GoRoute(
        path: '/verify-otp',
        builder: (_, state) {
          final args = state.extra as Map<String, dynamic>? ?? {};
          return VerifyOtpScreen(
            verificationId: args['verificationId'] ?? '',
            phoneNumber: args['phoneNumber'] ?? '',
          );
        },
      ),
      GoRoute(
        path: '/reset-password-phone',
        builder: (_, state) {
          final args = state.extra as Map<String, dynamic>? ?? {};
          return ResetPasswordPhoneScreen(
            resetToken: args['resetToken'] ?? '',
            idToken: args['idToken'] ?? '',
            phoneNumber: args['phoneNumber'] ?? '',
          );
        },
      ),
      GoRoute(
        path: '/reset-password',
        pageBuilder: (context, state) {
          final uri = state.extra as Uri?;
          return MaterialPage(
            fullscreenDialog: true,
            child: ResetPasswordScreen(
              deepLinkUri: uri ?? Uri.parse('com.vyta.vyta_mobile://reset-password'),
            ),
          );
        },
      ),
      GoRoute(path: '/onboarding-carousel', builder: (_, __) => const OnboardingCarousel()),
      GoRoute(path: '/onboarding', builder: (_, __) => const OnboardingPage()),
      GoRoute(path: '/home', builder: (_, __) => const HomeScreen()),
      GoRoute(path: '/qr', builder: (_, __) => const QRDisplayScreen()),
      GoRoute(path: '/pin', builder: (_, __) => const SetPinScreen()),
      GoRoute(path: '/history', builder: (_, __) => const HistoryScreen()),
      GoRoute(
        path: '/history/:sessionId',
        builder: (_, state) => SessionDetailScreen(
          sessionId: state.pathParameters['sessionId']!,
        ),
      ),
      GoRoute(path: '/profile', builder: (_, __) => const EditProfileScreen()),
      GoRoute(path: '/settings', builder: (_, __) => const SettingsScreen()),
      GoRoute(path: '/help', builder: (_, __) => const HelpScreen()),
    ],
  );
});

class VYTAApp extends ConsumerStatefulWidget {
  const VYTAApp({super.key});

  @override
  ConsumerState<VYTAApp> createState() => _VYTAAppState();
}

class _VYTAAppState extends ConsumerState<VYTAApp> {
  bool _deepLinkHandled = false;

  @override
  Widget build(BuildContext context) {
    final router = ref.watch(routerProvider);
    final deepLink = ref.watch(deepLinkProvider);

    if (deepLink != null && !_deepLinkHandled) {
      _deepLinkHandled = true;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        router.push('/reset-password', extra: deepLink);
        ref.read(deepLinkProvider.notifier).state = null;
      });
    }

    return MaterialApp.router(
      title: 'VYTA',
      theme: AppTheme.lightTheme,
      routerConfig: router,
      debugShowCheckedModeBanner: false,
    );
  }
}
