# Lesson 6.2: Database Management

## Learning Objectives

By the end of this lesson, you will understand:

- Database migrations
- Backup strategies
- Database versioning
- How to manage MongoDB for the Expense Tracker application
- Automated backups
- Database rollback strategies

## Database Migrations

### What are Migrations?

**Migrations** are scripts that modify database schema in a controlled way.

### Why Migrations?

- **Version Control**: Track schema changes
- **Reproducibility**: Same schema everywhere
- **Rollback**: Undo changes if needed
- **Team Collaboration**: Consistent schema

## MongoDB Migrations

### Using Mongoose Migrations

**Expense Tracker Migration Example**:

```javascript
// migrations/001-add-user-index.js
module.exports = {
  async up(db) {
    await db.collection('users').createIndex({ email: 1 }, { unique: true });
  },
  
  async down(db) {
    await db.collection('users').dropIndex({ email: 1 });
  }
};
```

### Migration Tools

- **migrate-mongo**: MongoDB migration tool
- **Mongoose**: Built-in migration support
- **Custom scripts**: Simple migration scripts

## Backup Strategies

### Why Backup?

- **Data Loss Prevention**: Protect against accidental deletion
- **Disaster Recovery**: Recover from failures
- **Compliance**: Meet regulatory requirements
- **Point-in-Time Recovery**: Restore to specific time

### Backup Types

#### 1. Full Backup

Complete copy of database.

#### 2. Incremental Backup

Only changed data since last backup.

#### 3. Continuous Backup

Real-time backup (MongoDB Atlas).

## Expense Tracker: MongoDB Atlas Backups

### Automated Backups

**MongoDB Atlas** provides automated backups:

1. **Enable Backups**: In Atlas dashboard
2. **Schedule**: Daily backups
3. **Retention**: Keep backups for 30 days
4. **Point-in-Time Recovery**: Restore to any time

### Manual Backup

```bash
# Export data
mongoexport --uri="mongodb://..." --collection=expenses --out=expenses.json

# Import data
mongoimport --uri="mongodb://..." --collection=expenses --file=expenses.json
```

## Database Versioning

### Version Control Schema

**Track schema changes** in version control:

```
migrations/
├── 001-initial-schema.js
├── 002-add-user-index.js
├── 003-add-expense-category.js
└── 004-add-receipt-storage.js
```

## Rollback Strategies

### How to Rollback

1. **Run Down Migration**: Execute reverse migration
2. **Restore Backup**: Restore from backup
3. **Manual Fix**: Manually fix data

**Expense Tracker**:
- Keep migration scripts reversible
- Test rollbacks in staging
- Document rollback procedures

## Key Takeaways

1. **Use migrations** for schema changes
2. **Automate backups** regularly
3. **Version control** migrations
4. **Test rollbacks** before production
5. **Document procedures** for recovery

---

**Next Lesson**: [Lesson 7.1: Testing Automation](LESSON_7_1_TESTING_AUTOMATION.md)

