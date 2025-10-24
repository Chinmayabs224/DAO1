#!/bin/bash

# ProjectX DAO - Security Setup Script
# This script helps set up secure environment variables and configuration

echo "================================================"
echo "ProjectX DAO - Security Setup"
echo "================================================"
echo ""

# Check if .env already exists
if [ -f ".env" ]; then
    echo "⚠️  .env file already exists!"
    read -p "Do you want to overwrite it? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "Aborting. Existing .env file preserved."
        exit 1
    fi
fi

echo "Creating .env file from template..."
cp .env.example .env

echo ""
echo "Generating secure secrets..."
echo ""

# Generate secrets
CSRF_SECRET=$(openssl rand -hex 32)
SESSION_SECRET=$(openssl rand -hex 32)
JWT_SECRET=$(openssl rand -hex 32)
TEST_PRIVATE_KEY=$(openssl rand -hex 32)
TEST_SOURCE_PRIVATE_KEY=$(openssl rand -hex 32)
PROPOSAL_PRIVATE_KEY=$(openssl rand -hex 32)

# Update .env file with generated secrets
if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS
    sed -i '' "s/your_random_csrf_secret_here/$CSRF_SECRET/" .env
    sed -i '' "s/your_random_session_secret_here/$SESSION_SECRET/" .env
    sed -i '' "s/your_random_jwt_secret_here/$JWT_SECRET/" .env
    sed -i '' "s/your_test_private_key_here/$TEST_PRIVATE_KEY/" .env
    sed -i '' "s/your_test_source_private_key_here/$TEST_SOURCE_PRIVATE_KEY/" .env
    sed -i '' "s/your_proposal_private_key_here/$PROPOSAL_PRIVATE_KEY/" .env
else
    # Linux
    sed -i "s/your_random_csrf_secret_here/$CSRF_SECRET/" .env
    sed -i "s/your_random_session_secret_here/$SESSION_SECRET/" .env
    sed -i "s/your_random_jwt_secret_here/$JWT_SECRET/" .env
    sed -i "s/your_test_private_key_here/$TEST_PRIVATE_KEY/" .env
    sed -i "s/your_test_source_private_key_here/$TEST_SOURCE_PRIVATE_KEY/" .env
    sed -i "s/your_proposal_private_key_here/$PROPOSAL_PRIVATE_KEY/" .env
fi

echo "✅ Secure secrets generated and added to .env"
echo ""

# Set secure file permissions
chmod 600 .env
echo "✅ Set secure file permissions (600) on .env"
echo ""

echo "================================================"
echo "Security Setup Complete!"
echo "================================================"
echo ""
echo "⚠️  IMPORTANT SECURITY NOTES:"
echo ""
echo "1. The .env file contains sensitive secrets"
echo "2. NEVER commit .env to version control"
echo "3. Keep .env file permissions at 600 (owner read/write only)"
echo "4. Rotate secrets regularly in production"
echo "5. Use different secrets for each environment"
echo ""
echo "📝 Next Steps:"
echo ""
echo "1. Review and customize .env file if needed:"
echo "   nano .env"
echo ""
echo "2. Update database credentials in .env"
echo "3. Configure IPFS URLs if using IPFS"
echo "4. Set appropriate CORS origins"
echo ""
echo "5. Run tests to verify setup:"
echo "   cd projectx && go test ./..."
echo ""
echo "6. Review remaining security fixes:"
echo "   cat FIXES_APPLIED_SUMMARY.md"
echo ""
echo "================================================"
