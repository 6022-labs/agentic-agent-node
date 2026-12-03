import PaymentReceiveRuleForm from "@/components/dashboard/payments/forms/payment-receive-rule-form"
import type {
  PaymentReceiveRuleFormField,
  PaymentReceiveRuleFormSchemaType,
} from "@/components/dashboard/payments/forms/payment-receive-rule-form/payment-receive-rule-form-schema"
import type { PaymentReceiveRule } from "@/models/payment-receive-policy"
import type { FormCompletionResult } from "@/models/api/validation-error"

import RuleDialog from "./rule-dialog"

type Props = {
  agentWalletAddress: string
  // When set, the dialog edits this rule instead of adding one.
  initialRule?: PaymentReceiveRule
  onSave: (
    values: PaymentReceiveRuleFormSchemaType
  ) => Promise<FormCompletionResult<PaymentReceiveRuleFormField, "saved">>
}

export default function PaymentReceiveRuleDialog({
  agentWalletAddress,
  initialRule,
  onSave,
}: Props) {
  return (
    <RuleDialog<PaymentReceiveRuleFormSchemaType, PaymentReceiveRuleFormField>
      editLabel={
        initialRule ? `Edit pricing rule ${initialRule.name}` : undefined
      }
      addLabel="Add pricing rule"
      title={initialRule ? "Edit pricing rule" : "Add pricing rule"}
      description="One token, and what each group of callers pays per call."
      docsAnchor="who-can-call-your-agent"
      formId="payment-receive-rule-form"
      onSave={onSave}
    >
      {(onFormComplete) => (
        <PaymentReceiveRuleForm
          agentWalletAddress={agentWalletAddress}
          initialRule={initialRule}
          onFormComplete={onFormComplete}
        />
      )}
    </RuleDialog>
  )
}
