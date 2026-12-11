import Ionicons from '@expo/vector-icons/Ionicons';
import { router } from 'expo-router';
import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../../auth/AuthContext';
import { Logo } from '../../components/Logo';
import { MenuRow } from '../../components/MenuRow';
import { colors } from '../../theme';

export default function HomeScreen() {
  const { user } = useAuth();
  const firstName = user?.name.split(' ')[0];

  return (
    <ScrollView style={styles.screen} contentContainerStyle={styles.content}>
      <SafeAreaView edges={['top']} style={styles.header}>
        <View style={styles.headerRow}>
          <Logo size={36} inverted showName />
          <Pressable style={styles.avatar} onPress={() => router.push('/profile')}>
            <Ionicons name="person" size={18} color={colors.accent} />
          </Pressable>
        </View>
        <Text style={styles.greeting}>{firstName ? `Hello, ${firstName}` : 'Hello'}</Text>
        <Text style={styles.greetingSubtitle}>What would you like to do today?</Text>
      </SafeAreaView>

      <View style={styles.actions}>
        <Pressable
          style={({ pressed }) => [styles.action, pressed && styles.actionPressed]}
          onPress={() => router.push('/scan')}
        >
          <View style={styles.actionIcon}>
            <Ionicons name="qr-code-outline" size={26} color={colors.accent} />
          </View>
          <Text style={styles.actionTitle}>IPS scan</Text>
          <Text style={styles.actionDescription}>Scan and pay</Text>
        </Pressable>
        <Pressable
          style={({ pressed }) => [styles.action, pressed && styles.actionPressed]}
          onPress={() => router.push('/payment')}
        >
          <View style={styles.actionIcon}>
            <Ionicons name="send-outline" size={24} color={colors.accent} />
          </View>
          <Text style={styles.actionTitle}>New payment</Text>
          <Text style={styles.actionDescription}>Enter details</Text>
        </Pressable>
      </View>

      <Text style={styles.sectionTitle}>Services</Text>
      <View style={styles.menu}>
        <MenuRow
          icon="swap-horizontal-outline"
          title="Payments"
          description="Pay bills and send money"
          onPress={() => router.push('/payments')}
        />
        <View style={styles.divider} />
        <MenuRow
          icon="person-outline"
          title="Profile"
          description="Your details and settings"
          onPress={() => router.push('/profile')}
        />
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.background,
  },
  content: {
    paddingBottom: 24,
  },
  header: {
    backgroundColor: colors.accent,
    paddingHorizontal: 24,
    paddingTop: 16,
    paddingBottom: 64,
  },
  headerRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  avatar: {
    width: 40,
    height: 40,
    borderRadius: 20,
    backgroundColor: colors.surface,
    alignItems: 'center',
    justifyContent: 'center',
  },
  greeting: {
    marginTop: 28,
    fontSize: 26,
    fontWeight: '700',
    color: colors.surface,
  },
  greetingSubtitle: {
    marginTop: 4,
    color: colors.accentLight,
  },
  actions: {
    flexDirection: 'row',
    gap: 12,
    marginTop: -40,
    paddingHorizontal: 24,
  },
  action: {
    flex: 1,
    backgroundColor: colors.surface,
    borderRadius: 16,
    padding: 16,
    shadowColor: '#000',
    shadowOpacity: 0.08,
    shadowRadius: 12,
    shadowOffset: { width: 0, height: 4 },
    elevation: 3,
  },
  actionPressed: {
    backgroundColor: colors.background,
  },
  actionIcon: {
    width: 48,
    height: 48,
    borderRadius: 24,
    backgroundColor: colors.accentLight,
    alignItems: 'center',
    justifyContent: 'center',
    marginBottom: 12,
  },
  actionTitle: {
    fontSize: 16,
    fontWeight: '600',
    color: colors.text,
  },
  actionDescription: {
    marginTop: 2,
    color: colors.textMuted,
  },
  sectionTitle: {
    marginTop: 32,
    marginBottom: 12,
    paddingHorizontal: 24,
    fontSize: 13,
    fontWeight: '600',
    color: colors.textMuted,
    textTransform: 'uppercase',
    letterSpacing: 0.8,
  },
  menu: {
    marginHorizontal: 24,
    borderRadius: 16,
    overflow: 'hidden',
  },
  divider: {
    height: StyleSheet.hairlineWidth,
    backgroundColor: colors.border,
    marginLeft: 70,
  },
});
