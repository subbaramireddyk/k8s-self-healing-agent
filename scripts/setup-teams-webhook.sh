#!/bin/bash
set -e

echo "================================================"
echo "Microsoft Teams Webhook Setup for K8s Healing Agent"
echo "================================================"
echo ""

echo "This script will help you set up a Microsoft Teams webhook for the K8s Self-Healing Agent."
echo ""

# Check if webhook URL is provided
if [ -z "$1" ]; then
    echo "Please follow these steps to create a Teams webhook:"
    echo ""
    echo "1. Open Microsoft Teams"
    echo "2. Navigate to the channel where you want to receive alerts"
    echo "3. Click on the '...' menu next to the channel name"
    echo "4. Select 'Connectors' or 'Workflows'"
    echo "5. Search for 'Incoming Webhook'"
    echo "6. Click 'Configure' or 'Add'"
    echo "7. Provide a name (e.g., 'K8s Healing Agent')"
    echo "8. Optionally upload an icon"
    echo "9. Click 'Create'"
    echo "10. Copy the webhook URL"
    echo ""
    echo "Usage: $0 <TEAMS_WEBHOOK_URL>"
    echo ""
    exit 1
fi

WEBHOOK_URL="$1"

# Validate webhook URL
if [[ ! "$WEBHOOK_URL" =~ ^https://.*webhook.* ]]; then
    echo "Error: Invalid webhook URL format"
    echo "Expected format: https://outlook.office.com/webhook/..."
    exit 1
fi

echo "Testing webhook connection..."
echo ""

# Send test message
RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$WEBHOOK_URL" \
    -H "Content-Type: application/json" \
    -d '{
        "type": "message",
        "attachments": [{
            "contentType": "application/vnd.microsoft.card.adaptive",
            "content": {
                "type": "AdaptiveCard",
                "body": [{
                    "type": "TextBlock",
                    "size": "Large",
                    "weight": "Bolder",
                    "text": "✅ K8s Healing Agent Setup"
                }, {
                    "type": "TextBlock",
                    "text": "Webhook connection successful! You will receive alerts from the K8s Self-Healing Agent in this channel.",
                    "wrap": true
                }],
                "$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
                "version": "1.4"
            }
        }]
    }')

if [ "$RESPONSE" = "200" ]; then
    echo "✅ Success! Test message sent to Teams."
    echo ""
    echo "Next steps:"
    echo ""
    echo "1. Save the webhook URL as an environment variable:"
    echo "   export TEAMS_WEBHOOK_URL='$WEBHOOK_URL'"
    echo ""
    echo "2. Install the agent with Helm:"
    echo "   helm install k8s-healing-agent ./deploy/helm/k8s-healing-agent \\"
    echo "     --create-namespace \\"
    echo "     --namespace k8s-healing-agent \\"
    echo "     --set config.notifications.teams.enabled=true \\"
    echo "     --set config.notifications.teams.webhookURL=\"\${TEAMS_WEBHOOK_URL}\""
    echo ""
    echo "3. Or create a Kubernetes secret:"
    echo "   kubectl create secret generic k8s-healing-agent \\"
    echo "     --from-literal=teams-webhook-url=\"\${TEAMS_WEBHOOK_URL}\" \\"
    echo "     --namespace k8s-healing-agent"
    echo ""
else
    echo "❌ Failed to send test message. HTTP status: $RESPONSE"
    echo ""
    echo "Please verify:"
    echo "- The webhook URL is correct"
    echo "- The webhook is still active in Teams"
    echo "- You have network connectivity to Teams"
    exit 1
fi
