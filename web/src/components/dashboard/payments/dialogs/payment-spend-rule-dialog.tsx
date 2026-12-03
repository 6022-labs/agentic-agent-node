import PaymentSpendRuleForm from "@/components/dashboard/payments/forms/payment-spend-rule-form"
import type {
  PaymentSpendRuleFormField,
  PaymentSpendRuleFormSchemaType,
} from "@/components/dashboard/payments/forms/payment-spend-rule-form/payment-spend-rule-form-schema"
import type { PaymentSpendRule } from "@/models/payment-spend-policy"
import type { FormCompletionResult } from "@/models/api/validation-error"

import RuleDialog from "./rule-dialog"

type Props = {
  // When set, the dialog edits this rule instead of adding one.
  initialRule?: PaymentSpendRule
  onSave: (
    values: PaymentSpendRuleFormSchemaType
  ) => Promise<FormCompletionResult<PaymentSpendRuleFormField, "saved">>
}

export default function PaymentSpendRuleDialog({ initialRule, onSave }: Props) {
  return (
    <RuleDialog<PaymentSpendRuleFormSchemaType, PaymentSpendRuleFormField>
      editLabel={
        initialRule ? `Edit spend rule ${initialRule.name}` : undefined
      }
      addLabel="Add spend rule"
      title={initialRule ? "Edit spend rule" : "Add spend rule"}
      description="How much the agent may pay in one token."
      docsAnchor="spending"
      formId="payment-spend-rule-form"
      onSave={onSave}
    >
      {(onFormComplete) => (
        <PaymentSpendRuleForm
          initialRule={initialRule}
          onFormComplete={onFormComplete}
        />
      )}
    </RuleDialog>
  )
}
