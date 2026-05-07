<?php

namespace App\Controller;

use App\Entity\User as UserEntity;
use App\Service\User;
use Symfony\Bundle\FrameworkBundle\Controller\AbstractController;
use Symfony\Component\HttpFoundation\JsonResponse;
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\Routing\Attribute\Route;
use Symfony\Component\Serializer\SerializerInterface;

#[Route('/api/users', name: 'api_users_')]
class UserController extends AbstractController
{
    #[Route('', name: 'list', methods: ['GET'])]
    public function list(User $userService, SerializerInterface $serializer): JsonResponse
    {
        $users = $userService->list();

        $data = $serializer->serialize($users, 'json');

        return new JsonResponse($data, JsonResponse::HTTP_OK, [], true);
    }

    #[Route('', name: 'create_user', methods: ['POST'])]
    public function create(Request $request, User $userService, SerializerInterface $serializer): JsonResponse
    {
        try {
            $jsonData = $request->getContent();
            $user = $serializer->deserialize($jsonData, UserEntity::class, 'json');

            $user = $userService->create($user);

            $data = $serializer->serialize($user, 'json');

            return new JsonResponse($data, JsonResponse::HTTP_CREATED, [], true);
        } catch (\InvalidArgumentException $e) {
            return new JsonResponse(
                ['error' => $e->getMessage()],
                JsonResponse::HTTP_BAD_REQUEST
            );
        } catch (\RuntimeException $e) {
            return new JsonResponse(
                ['error' => $e->getMessage()],
                JsonResponse::HTTP_CONFLICT
            );
        }
    }
}
