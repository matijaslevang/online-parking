import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { Alert, Pressable, ScrollView, StyleSheet, Text, TextInput, View } from 'react-native';

type PaymentParams = {
  paymentId?: string;
  recipientName?: string;
  recipientAccount?: string;
  amountRsd?: string;
  paymentCode?: string;
  purpose?: string;
  reference?: string;
};

export default function PaymentScreen() {
  const params = useLocalSearchParams<PaymentParams>();
  // A scanned payment must be paid exactly as the merchant created it, so its fields cannot be changed.
  const fromQRCode = params.paymentId !== undefined;

  const [recipientName, setRecipientName] = useState(params.recipientName ?? '');
  const [recipientAccount, setRecipientAccount] = useState(params.recipientAccount ?? '');
  const [amountRsd, setAmountRsd] = useState(params.amountRsd ?? '');
  const [paymentCode, setPaymentCode] = useState(params.paymentCode ?? '');
  const [purpose, setPurpose] = useState(params.purpose ?? '');
  const [reference, setReference] = useState(params.reference ?? '');

  const requiredFilled = recipientName !== '' && recipientAccount !== '' && amountRsd !== '' && paymentCode !== '';

  function handlePay() {
    Alert.alert('Pay', 'Paying is not available yet.');
  }

  return (
    <ScrollView style={styles.container} contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
      {fromQRCode && <Text style={styles.notice}>Filled from the scanned IPS QR code.</Text>}

      <Field label="Recipient" value={recipientName} onChange={setRecipientName} editable={!fromQRCode} />
      <Field
        label="Recipient account"
        value={recipientAccount}
        onChange={setRecipientAccount}
        editable={!fromQRCode}
        keyboardType="number-pad"
      />
      <Field
        label="Amount (RSD)"
        value={amountRsd}
        onChange={setAmountRsd}
        editable={!fromQRCode}
        keyboardType="decimal-pad"
      />
      <Field
        label="Payment code"
        value={paymentCode}
        onChange={setPaymentCode}
        editable={!fromQRCode}
        keyboardType="number-pad"
      />
      <Field label="Purpose" value={purpose} onChange={setPurpose} editable={!fromQRCode} />
      <Field label="Reference number" value={reference} onChange={setReference} editable={!fromQRCode} />

      <Pressable
        style={({ pressed }) => [styles.button, pressed && styles.buttonPressed, !requiredFilled && styles.buttonDisabled]}
        onPress={handlePay}
        disabled={!requiredFilled}
      >
        <Text style={styles.buttonText}>Pay</Text>
      </Pressable>
    </ScrollView>
  );
}

type FieldProps = {
  label: string;
  value: string;
  onChange: (value: string) => void;
  editable: boolean;
  keyboardType?: 'default' | 'number-pad' | 'decimal-pad';
};

function Field({ label, value, onChange, editable, keyboardType = 'default' }: FieldProps) {
  return (
    <View style={styles.field}>
      <Text style={styles.label}>{label}</Text>
      <TextInput
        style={[styles.input, !editable && styles.inputReadOnly]}
        value={value}
        onChangeText={onChange}
        editable={editable}
        keyboardType={keyboardType}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#f8fafc',
  },
  content: {
    padding: 24,
    gap: 16,
  },
  notice: {
    color: '#15803d',
  },
  field: {
    gap: 6,
  },
  label: {
    color: '#475569',
  },
  input: {
    backgroundColor: '#fff',
    borderColor: '#cbd5e1',
    borderWidth: 1,
    borderRadius: 8,
    padding: 12,
    color: '#1e293b',
  },
  inputReadOnly: {
    backgroundColor: '#f1f5f9',
  },
  button: {
    marginTop: 8,
    backgroundColor: '#1e293b',
    borderRadius: 8,
    padding: 16,
    alignItems: 'center',
  },
  buttonPressed: {
    backgroundColor: '#334155',
  },
  buttonDisabled: {
    backgroundColor: '#94a3b8',
  },
  buttonText: {
    color: '#fff',
    fontWeight: '600',
  },
});
