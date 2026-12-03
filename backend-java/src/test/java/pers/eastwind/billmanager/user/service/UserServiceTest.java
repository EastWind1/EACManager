package pers.eastwind.billmanager.user.service;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import pers.eastwind.billmanager.common.BaseServiceTest;
import pers.eastwind.billmanager.common.model.PageResult;
import pers.eastwind.billmanager.common.model.QueryParam;
import pers.eastwind.billmanager.security.model.RoleDTO;
import pers.eastwind.billmanager.security.service.AuthenticateService;
import pers.eastwind.billmanager.security.util.AuthUtil;
import pers.eastwind.billmanager.user.model.UserDTO;

import java.util.List;

import static org.junit.jupiter.api.Assertions.*;

/**
 * UserService 集成测试
 */
class UserServiceTest extends BaseServiceTest {

    @Autowired
    private UserService userService;

    @Autowired
    private AuthenticateService authenticateService;

    private UserDTO testUser;

    @BeforeEach
    protected void setUp() {
        setAdmin();
        testUser = new UserDTO();
        testUser.setUsername("innerTestUser");
        testUser.setPassword("password123");
        testUser.setName("测试用户");
        testUser.setRoles(List.of(new RoleDTO(null, "USER", "普通用户", 2, false)));
    }

    @Test
    @DisplayName("测试创建用户")
    void shouldCreateUser() {
        UserDTO createdUser = userService.create(testUser);

        assertNotNull(createdUser.getId());
        assertEquals(testUser.getUsername(), createdUser.getUsername());
        assertEquals(testUser.getName(), createdUser.getName());
        assertEquals(List.of("USER"), createdUser.getRoles().stream().map(RoleDTO::getCode).toList());
    }

    @Test
    @DisplayName("测试更新用户资料")
    void shouldUpdateUser() {
        UserDTO createdUser = userService.create(testUser);

        createdUser.setName("更新后的名称");
        createdUser.setPhone("13800138000");
        UserDTO updatedUser = userService.update(createdUser);

        assertEquals("更新后的名称", updatedUser.getName());
        assertEquals("13800138000", updatedUser.getPhone());
    }

    @Test
    @DisplayName("用户名不能通过资料更新修改")
    void shouldRejectChangingUsername() {
        UserDTO createdUser = userService.create(testUser);
        createdUser.setUsername("changedName");

        RuntimeException ex = assertThrows(RuntimeException.class, () -> userService.update(createdUser));
        assertTrue(ex.getMessage().contains("用户名不能修改"));
    }

    @Test
    @DisplayName("测试登录成功")
    void shouldLoginSuccessfully() {
        userService.create(testUser);

        var result = userService.login(testUser.getUsername(), "password123");

        assertNotNull(result.token());
        assertEquals(testUser.getUsername(), result.user().getUsername());
    }

    @Test
    @DisplayName("测试登录失败 - 密码错误")
    void shouldFailLoginWithWrongPassword() {
        userService.create(testUser);
        assertThrows(RuntimeException.class, () -> userService.login(testUser.getUsername(), "wrongpassword"));
    }

    @Test
    @DisplayName("测试创建重复用户名")
    void shouldNotCreateDuplicateUsername() {
        userService.create(testUser);

        UserDTO duplicate = new UserDTO();
        duplicate.setUsername(testUser.getUsername());
        duplicate.setPassword("password456");
        duplicate.setName("重复用户");
        duplicate.setRoles(List.of(new RoleDTO(null, "USER", "普通用户", 2, false)));

        RuntimeException ex = assertThrows(RuntimeException.class, () -> userService.create(duplicate));
        assertTrue(ex.getMessage().contains("用户名已存在"));
    }

    @Test
    @DisplayName("测试禁用用户后无法登录")
    void shouldFailLoginWhenDisabled() {
        UserDTO createdUser = userService.create(testUser);
        authenticateService.disable(createdUser.getId());

        RuntimeException ex = assertThrows(RuntimeException.class,
                () -> userService.login(testUser.getUsername(), "password123"));
        assertTrue(ex.getMessage().contains("用户已禁用"));
    }

    @Test
    @DisplayName("管理员不能禁用自己")
    void shouldRejectDisablingSelf() {
        Integer adminId = AuthUtil.getCurUser().getId();

        RuntimeException ex = assertThrows(RuntimeException.class,
                () -> authenticateService.disable(adminId));
        assertTrue(ex.getMessage().contains("不能禁用自己"));
    }

    @Test
    @DisplayName("非管理员只能看到自己的账户")
    void shouldReturnOnlySelfForNonAdmin() {
        setUser();

        QueryParam queryParam = new QueryParam();
        queryParam.setPageIndex(0);
        queryParam.setPageSize(10);

        PageResult<UserDTO> result = userService.getAll(queryParam);

        assertEquals(1, result.totalCount());
        assertEquals("baseTestUser", result.items().getFirst().getUsername());
    }
}
