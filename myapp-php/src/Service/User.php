<?php

namespace App\Service;

use App\Entity\User as UserEntity;
use App\Repository\UserRepository;
use Doctrine\DBAL\Exception\UniqueConstraintViolationException;
use Symfony\Component\Validator\Validator\ValidatorInterface;

class User 
{
    public function __construct(
        protected UserRepository $userRepository,
        protected ValidatorInterface $validator
    )
    {}

    public function list(): array
    {
        return $this->userRepository->findAll();
    }

    public function create(UserEntity $user): UserEntity
    {
        $errors = $this->validator->validate($user);
        if (count($errors) > 0) {
            throw new \InvalidArgumentException($errors[0]->getMessage());
        }

        try {
            return $this->userRepository->save($user);
        } catch (UniqueConstraintViolationException $e) {
            throw new \RuntimeException('A user with this email already exists', 409);
        }
    }
}
