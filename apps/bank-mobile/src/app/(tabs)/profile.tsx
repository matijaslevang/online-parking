import Ionicons from '@expo/vector-icons/Ionicons';
import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';

import { useAuth } from '../../auth/AuthContext';
import { colors } from '../../theme';

export default function ProfileScreen() {
  const { user, logOut } = useAuth();

  return (
    <ScrollView style={styles.screen} contentContainerStyle={styles.content}>
      <View style={styles.card}>
        <View style={styles.avatar}>
          <Ionicons name="person" size={32} color={colors.accent} />
        </View>
        <Text style={styles.name}>{user?.name ?? 'Customer'}</Text>
      </View>

      {user && (
        <View style={styles.details}>
          <DetailRow label="Username" value={user.username} />
          <View style={styles.divider} />
          <DetailRow label="Email" value={user.email} />
        </View>
      )}

      <Pressable style={({ pressed }) => [styles.logOut, pressed && styles.logOutPressed]} onPress={logOut}>
        <Ionicons name="log-out-outline" size={20} color={colors.accent} />
        <Text style={styles.logOutText}>Log out</Text>
      </Pressable>
    </ScrollView>
  );
}

function DetailRow({ label, value }: { label: string; value: string }) {
  return (
    <View style={styles.detailRow}>
      <Text style={styles.detailLabel}>{label}</Text>
      <Text style={styles.detailValue}>{value}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.background,
  },
  content: {
    padding: 24,
    gap: 16,
  },
  card: {
    alignItems: 'center',
    backgroundColor: colors.surface,
    borderRadius: 16,
    padding: 24,
  },
  avatar: {
    width: 72,
    height: 72,
    borderRadius: 36,
    backgroundColor: colors.accentLight,
    alignItems: 'center',
    justifyContent: 'center',
    marginBottom: 12,
  },
  name: {
    fontSize: 20,
    fontWeight: '700',
    color: colors.text,
  },
  details: {
    backgroundColor: colors.surface,
    borderRadius: 16,
    paddingHorizontal: 16,
  },
  detailRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    paddingVertical: 14,
  },
  detailLabel: {
    color: colors.textMuted,
  },
  detailValue: {
    color: colors.text,
    fontWeight: '500',
  },
  divider: {
    height: StyleSheet.hairlineWidth,
    backgroundColor: colors.border,
  },
  logOut: {
    flexDirection: 'row',
    justifyContent: 'center',
    alignItems: 'center',
    gap: 8,
    backgroundColor: colors.surface,
    borderRadius: 16,
    paddingVertical: 16,
  },
  logOutPressed: {
    backgroundColor: colors.accentLight,
  },
  logOutText: {
    color: colors.accent,
    fontSize: 16,
    fontWeight: '600',
  },
});
