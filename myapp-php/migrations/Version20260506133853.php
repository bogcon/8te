<?php

declare(strict_types=1);

namespace DoctrineMigrations;

use Doctrine\DBAL\Schema\Schema;
use Doctrine\Migrations\AbstractMigration;

/**
 * Auto-generated Migration: Please modify to your needs!
 */
final class Version20260506133853 extends AbstractMigration
{
    public function getDescription(): string
    {
        return 'Insert 5 dummy users';
    }

    public function up(Schema $schema): void
    {
        $users = [
            ['Alice',   'Johnson', 'alice.johnson@example.com',  '+1-555-0101'],
            ['Bob',     'Smith',   'bob.smith@example.com',      '+1-555-0102'],
            ['Carol',   'Williams','carol.williams@example.com', '+1-555-0103'],
            ['David',   'Brown',   'david.brown@example.com',    null],
            ['Eve',     'Davis',   'eve.davis@example.com',      '+1-555-0105'],
        ];

        foreach ($users as [$firstName, $lastName, $email, $telephone]) {
            $this->addSql(
                'INSERT INTO `user` (first_name, last_name, email, telephone) VALUES (?, ?, ?, ?)',
                [$firstName, $lastName, $email, $telephone]
            );
        }
    }

    public function down(Schema $schema): void
    {
        $emails = [
            'alice.johnson@example.com',
            'bob.smith@example.com',
            'carol.williams@example.com',
            'david.brown@example.com',
            'eve.davis@example.com',
        ];

        foreach ($emails as $email) {
            $this->addSql('DELETE FROM `user` WHERE email = ?', [$email]);
        }
    }
}
