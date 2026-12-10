import Ionicons from '@expo/vector-icons/Ionicons';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../auth/AuthContext';
import { Logo } from '../components/Logo';
import { colors } from '../theme';

const features: { icon: keyof typeof Ionicons.glyphMap; title: string; description: string }[] = [
  { icon: 'qr-code-outline', title: 'IPS scan and pay', description: 'Pay bills in seconds by scanning a QR code' },
  { icon: 'card-outline', title: 'Payments', description: 'Send money to any account in Serbia' },
  { icon: 'shield-checkmark-outline', title: 'Secure login', description: 'Your password is entered only on the bank page' },
];

export default function LoginScreen() {
  const { canLogIn, loginError, logIn } = useAuth();

  return (
    <View style={styles.screen}>
      <SafeAreaView edges={['top']} style={styles.hero}>
        <Logo size={64} inverted />
        <Text style={styles.heroTitle}>Welcome to Bank</Text>
        <Text style={styles.heroSubtitle}>Mobile banking, wherever you are</Text>
      </SafeAreaView>

      <SafeAreaView edges={['bottom']} style={styles.body}>
        <View style={styles.features}>
          {features.map((feature) => (
            <View key={feature.title} style={styles.feature}>
              <View style={styles.featureIcon}>
                <Ionicons name={feature.icon} size={22} color={colors.accent} />
              </View>
              <View style={styles.featureText}>
                <Text style={styles.featureTitle}>{feature.title}</Text>
                <Text style={styles.featureDescription}>{feature.description}</Text>
              </View>
            </View>
          ))}
        </View>

        <View>
          {loginError && <Text style={styles.error}>{loginError}</Text>}
          <Pressable
            style={({ pressed }) => [styles.button, pressed && styles.buttonPressed, !canLogIn && styles.buttonDisabled]}
            onPress={logIn}
            disabled={!canLogIn}
          >
            <Ionicons name="lock-closed" size={18} color={colors.surface} />
            <Text style={styles.buttonText}>{canLogIn ? 'Log in' : 'Connecting to the bank...'}</Text>
          </Pressable>
          <Text style={styles.help}>Need help? Call us at 0800 100 100</Text>
        </View>
      </SafeAreaView>
    </View>
  );
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.background,
  },
  hero: {
    backgroundColor: colors.accent,
    alignItems: 'center',
    paddingTop: 56,
    paddingBottom: 40,
    paddingHorizontal: 24,
    borderBottomLeftRadius: 32,
    borderBottomRightRadius: 32,
  },
  heroTitle: {
    marginTop: 20,
    fontSize: 26,
    fontWeight: '700',
    color: colors.surface,
  },
  heroSubtitle: {
    marginTop: 6,
    fontSize: 15,
    color: colors.accentLight,
  },
  body: {
    flex: 1,
    justifyContent: 'space-between',
    padding: 24,
  },
  features: {
    gap: 20,
    paddingTop: 8,
  },
  feature: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 14,
  },
  featureIcon: {
    width: 44,
    height: 44,
    borderRadius: 22,
    backgroundColor: colors.accentLight,
    alignItems: 'center',
    justifyContent: 'center',
  },
  featureText: {
    flex: 1,
  },
  featureTitle: {
    fontSize: 16,
    fontWeight: '600',
    color: colors.text,
  },
  featureDescription: {
    marginTop: 2,
    color: colors.textMuted,
  },
  button: {
    flexDirection: 'row',
    justifyContent: 'center',
    alignItems: 'center',
    gap: 8,
    backgroundColor: colors.accent,
    borderRadius: 12,
    paddingVertical: 16,
  },
  buttonPressed: {
    backgroundColor: colors.accentPressed,
  },
  buttonDisabled: {
    backgroundColor: colors.disabled,
  },
  buttonText: {
    color: colors.surface,
    fontSize: 16,
    fontWeight: '600',
  },
  error: {
    marginBottom: 12,
    color: colors.accent,
    textAlign: 'center',
  },
  help: {
    marginTop: 16,
    color: colors.textMuted,
    textAlign: 'center',
  },
});
